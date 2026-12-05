package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/mistowest/misters-news/internal/classifier"
	"github.com/mistowest/misters-news/internal/collector"
	"github.com/mistowest/misters-news/internal/config"
	"github.com/mistowest/misters-news/internal/model"
	"github.com/mistowest/misters-news/internal/publisher"
	"github.com/mistowest/misters-news/internal/storage"
	"github.com/mistowest/misters-news/internal/trends"
)

const maxOpenGraphLookupsPerCycle = 8
const maxConcurrentSourceFetches = 8

type App struct {
	cfg            config.Config
	collector      *collector.Collector
	trendCollector *trends.Collector
	store          *storage.Store
	publishers     map[string]*publisher.Publisher
	sources        []model.Source
}

func New(cfg config.Config) (*App, error) {
	data, err := os.ReadFile(cfg.SourcesPath)
	if err != nil {
		return nil, fmt.Errorf("ler fontes: %w", err)
	}
	var configured []model.Source
	if err := json.Unmarshal(data, &configured); err != nil {
		return nil, fmt.Errorf("fontes inválidas: %w", err)
	}
	sources := []model.Source{}
	seen := map[string]bool{}
	for _, source := range configured {
		if source.Name == "" || source.URL == "" {
			return nil, fmt.Errorf("fonte com nome ou URL vazio")
		}
		if seen[source.URL] {
			log.Printf("fonte duplicada ignorada: %s", source.URL)
			continue
		}
		seen[source.URL] = true
		if !source.Enabled {
			continue
		}
		if source.Category == "" {
			source.Category = "general"
		}
		if source.Type == "" {
			source.Type = "editorial"
		}
		if source.MaxItems <= 0 {
			source.MaxItems = 10
		}
		sources = append(sources, source)
	}
	if len(sources) == 0 {
		return nil, fmt.Errorf("nenhuma fonte habilitada")
	}
	store, err := storage.Open(cfg.DatabasePath)
	if err != nil {
		return nil, err
	}
	publishers := map[string]*publisher.Publisher{}
	for _, category := range config.Categories {
		webhook := cfg.CategoryWebhooks[category]
		if webhook == "" {
			store.Close()
			return nil, fmt.Errorf("webhook não configurado para categoria %s", category)
		}
		publishers[category] = publisher.New(webhook, cfg.HTTPTimeout, cfg.PublishInterval)
	}
	return &App{
		cfg:            cfg,
		collector:      collector.New(cfg.HTTPTimeout),
		trendCollector: trends.New(cfg.HTTPTimeout),
		store:          store,
		publishers:     publishers,
		sources:        sources,
	}, nil
}

func (a *App) Close() error { return a.store.Close() }

func (a *App) Run(ctx context.Context) error {
	log.Printf("MisTers News iniciado: intervalo_coleta=%s intervalo_tendencias=%s fontes_ativas=%d categorias=%d",
		a.cfg.PollInterval, a.cfg.TrendInterval, len(a.sources), len(a.publishers))
	if err := a.cycle(ctx); err != nil {
		log.Printf("ciclo inicial de notícias: %v", err)
	}
	if err := a.runTrendCycle(ctx); err != nil {
		log.Printf("ciclo inicial de tendências: %v", err)
	}

	newsTicker := time.NewTicker(a.cfg.PollInterval)
	defer newsTicker.Stop()
	trendTicker := time.NewTicker(a.cfg.TrendInterval)
	defer trendTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-newsTicker.C:
			if err := a.cycle(ctx); err != nil {
				log.Printf("ciclo de notícias: %v", err)
			}
		case <-trendTicker.C:
			if err := a.runTrendCycle(ctx); err != nil {
				log.Printf("ciclo de tendências: %v", err)
			}
		}
	}
}

type sourceFetchResult struct {
	items []model.News
	err   error
}

func (a *App) fetchSources(ctx context.Context) []sourceFetchResult {
	results := make([]sourceFetchResult, len(a.sources))
	jobs := make(chan int)
	workers := maxConcurrentSourceFetches
	if workers > len(a.sources) {
		workers = len(a.sources)
	}

	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				results[index].items, results[index].err = a.collector.Fetch(ctx, a.sources[index])
			}
		}()
	}

	for index := range a.sources {
		select {
		case jobs <- index:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return results
		}
	}
	close(jobs)
	wg.Wait()
	return results
}

func (a *App) cycle(ctx context.Context) error {
	ogLookups := 0
	fetched := a.fetchSources(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	for index, source := range a.sources {
		items, err := fetched[index].items, fetched[index].err
		if err != nil {
			log.Printf("coleta %s: %v", source.Name, err)
			continue
		}
		if len(items) > source.MaxItems {
			items = items[:source.MaxItems]
		}
		added := 0
		for _, n := range items {
			n.Language = classifier.Detect(n.Title + " " + n.Description)
			n.SourceType = source.Type
			analysis := classifier.Analyze(n.Title+" "+n.Description, source.Category)
			n.Category, n.Tags, n.Priority, n.Score = analysis.Category, analysis.Tags, analysis.Priority, analysis.Score
			ok, err := a.store.Insert(n)
			if err != nil {
				log.Printf("persistência %s: %v", source.Name, err)
				continue
			}
			if ok {
				added++
				if n.ImageURL == "" && ogLookups < maxOpenGraphLookupsPerCycle {
					ogLookups++
					if imageURL := a.collector.FetchPageImage(ctx, n.URL); imageURL != "" {
						if err := a.store.SetImageURLForURL(n.URL, imageURL); err != nil {
							log.Printf("imagem %s: %v", source.Name, err)
						}
					}
				}
			}
		}
		if added > 0 {
			log.Printf("%s: %d notícia(s) nova(s)", source.Name, added)
		}
	}
	pending, err := a.store.Pending(100)
	if err != nil {
		return err
	}
	for _, n := range pending {
		category := n.Category
		target := a.publishers[category]
		if target == nil {
			target = a.publishers["general"]
			category = "general"
		}
		if target == nil {
			return fmt.Errorf("destino Discord não configurado para categoria %s", category)
		}
		if err := target.Publish(ctx, n); err != nil {
			return fmt.Errorf("publicar notícia %d na categoria %s: %w", n.ID, category, err)
		}
		if err := a.store.MarkPublished(n.ID); err != nil {
			return fmt.Errorf("marcar notícia %d: %w", n.ID, err)
		}
		log.Printf("publicada categoria=%s idioma=%s prioridade=%s score=%d imagem=%t fonte=%s título=%s",
			category, n.Language, n.Priority, n.Score, n.ImageURL != "", n.Source, n.Title)
	}
	return nil
}
