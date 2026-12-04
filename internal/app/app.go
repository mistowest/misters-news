package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mistowest/misters-news/internal/classifier"
	"github.com/mistowest/misters-news/internal/collector"
	"github.com/mistowest/misters-news/internal/config"
	"github.com/mistowest/misters-news/internal/model"
	"github.com/mistowest/misters-news/internal/publisher"
	"github.com/mistowest/misters-news/internal/storage"
)

type App struct { cfg config.Config; collector *collector.Collector; store *storage.Store; publisher *publisher.Publisher; sources []model.Source }

func New(cfg config.Config) (*App,error) {
	data,err := os.ReadFile(cfg.SourcesPath); if err != nil { return nil,fmt.Errorf("ler fontes: %w",err) }
	var sources []model.Source
	if err := json.Unmarshal(data,&sources); err != nil { return nil,fmt.Errorf("fontes inválidas: %w",err) }
	if len(sources)==0 { return nil,fmt.Errorf("nenhuma fonte configurada") }
	for _,s := range sources { if s.Name=="" || s.URL=="" { return nil,fmt.Errorf("fonte com nome ou URL vazio") } }
	store,err := storage.Open(cfg.DatabasePath); if err != nil { return nil,err }
	return &App{cfg:cfg,collector:collector.New(cfg.HTTPTimeout),store:store,publisher:publisher.New(cfg.WebhookURL,cfg.HTTPTimeout,cfg.PublishInterval),sources:sources},nil
}
func (a *App) Close() error { return a.store.Close() }

func (a *App) Run(ctx context.Context) error {
	log.Printf("MisTers News iniciado: intervalo_coleta=%s fontes=%d idioma=%s",a.cfg.PollInterval,len(a.sources),a.cfg.NewsLanguage)
	if err := a.cycle(ctx); err != nil { log.Printf("ciclo inicial: %v",err) }
	ticker := time.NewTicker(a.cfg.PollInterval); defer ticker.Stop()
	for { select { case <-ctx.Done(): return ctx.Err(); case <-ticker.C: if err:=a.cycle(ctx); err!=nil { log.Printf("ciclo: %v",err) } } }
}
func (a *App) cycle(ctx context.Context) error {
	for _,source := range a.sources {
		items,err := a.collector.Fetch(ctx,source)
		if err != nil { log.Printf("coleta %s: %v",source.Name,err); continue }
		added:=0
		for _,n := range items {
			n.Language = classifier.Detect(n.Title+" "+n.Description)
			if !classifier.Allowed(n.Language,a.cfg.NewsLanguage) { continue }
			ok,err := a.store.Insert(n); if err != nil { log.Printf("persistência %s: %v",source.Name,err); continue }; if ok { added++ }
		}
		if added>0 { log.Printf("%s: %d notícia(s) nova(s)",source.Name,added) }
	}
	pending,err := a.store.Pending(100); if err != nil { return err }
	for _,n := range pending {
		if !classifier.Allowed(n.Language,a.cfg.NewsLanguage) { continue }
		if err := a.publisher.Publish(ctx,n); err != nil { return fmt.Errorf("publicar notícia %d: %w",n.ID,err) }
		if err := a.store.MarkPublished(n.ID); err != nil { return fmt.Errorf("marcar notícia %d: %w",n.ID,err) }
		log.Printf("publicada [%s] %s",n.Language,n.Title)
	}
	return nil
}
