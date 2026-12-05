package app

import (
	"context"
	"fmt"
	"html"
	"log"
	"regexp"
	"strings"

	"github.com/mistowest/misters-news/internal/trends"
)

var trendHTML = regexp.MustCompile("<[^>]*>")

func (a *App) runTrendCycle(ctx context.Context) error {
	items, err := a.trendCollector.Collect(ctx)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		log.Printf("Tech Trends: nenhuma tendência reconhecida nesta coleta")
		return nil
	}

	previous, err := a.store.LatestTrendScores()
	if err != nil {
		return fmt.Errorf("ler histórico de tendências: %w", err)
	}
	for i := range items {
		old, exists := previous[items[i].Name]
		switch {
		case !exists:
			items[i].Growth = "NOVO"
		case items[i].Score-old >= 5:
			items[i].Growth = fmt.Sprintf("↑ +%d", items[i].Score-old)
		case old-items[i].Score >= 5:
			items[i].Growth = fmt.Sprintf("↓ %d", items[i].Score-old)
		default:
			items[i].Growth = "estável"
		}
	}
	if err := a.store.SaveTrendSnapshot(items); err != nil {
		return fmt.Errorf("salvar histórico de tendências: %w", err)
	}

	log.Printf("Tech Trends: %d assunto(s) identificados; top=%s score=%d",
		len(items), items[0].Name, items[0].Score)

	due, err := a.store.TrendReportDue(a.cfg.TrendReportInterval)
	if err != nil {
		return fmt.Errorf("verificar intervalo do relatório de tendências: %w", err)
	}
	if !due {
		return nil
	}

	description, labels := buildTrendDigest(items)
	// All trend reports deliberately use the already configured GENERAL
	// webhook. The trend subsystem has no separate Discord destination.
	general := a.publishers["general"]
	if general == nil {
		return fmt.Errorf("DISCORD_WEBHOOK_GENERAL não está configurado para Tech Trends")
	}
	if err := general.PublishTrendDigest(ctx, description, labels); err != nil {
		return fmt.Errorf("publicar Tech Trends em DISCORD_WEBHOOK_GENERAL: %w", err)
	}
	if err := a.store.MarkTrendReportPublished(); err != nil {
		return fmt.Errorf("registrar publicação do relatório de tendências: %w", err)
	}
	log.Printf("Tech Trends: relatório publicado em DISCORD_WEBHOOK_GENERAL (%d assuntos)", len(labels))
	return nil
}

func buildTrendDigest(items []trends.Topic) (string, []string) {
	const maxTopics = 10
	if len(items) > maxTopics {
		items = items[:maxTopics]
	}
	var b strings.Builder
	b.WriteString("**RADAR DE TENDÊNCIAS TECNOLÓGICAS**\n")
	b.WriteString("_Assuntos identificados pelo crescimento e pela presença em fontes independentes._\n\n")
	labels := make([]string, 0, len(items))
	for i, item := range items {
		name := safeDiscordText(item.Name)
		line := fmt.Sprintf("**%02d. [%s](%s)** · **%d/100** · %s\n", i+1, name, item.URL, item.Score, item.Growth)
		b.WriteString(line)
		b.WriteString(fmt.Sprintf("Menções: %d · Fontes: %s\n", item.Mentions, strings.Join(item.Sources, ", ")))
		if summary := safeDiscordText(item.Summary); summary != "" {
			b.WriteString(summary)
			b.WriteString("\n")
		}
		b.WriteString("\n")
		labels = append(labels, fmt.Sprintf("%s (%d/100)", item.Name, item.Score))
	}
	description := strings.TrimSpace(b.String())
	runes := []rune(description)
	if len(runes) > 2900 {
		description = string(runes[:2897]) + "..."
	}
	return description, labels
}

func safeDiscordText(value string) string {
	value = html.UnescapeString(trendHTML.ReplaceAllString(value, " "))
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, "@everyone", "@\u200beveryone")
	value = strings.ReplaceAll(value, "@here", "@\u200bhere")
	return value
}
