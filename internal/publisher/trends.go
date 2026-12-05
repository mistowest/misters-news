package publisher

import (
	"context"
	"time"

	"github.com/mistowest/misters-news/internal/model"
)

// PublishTrendDigest routes every trends report through the existing general
// publisher. No additional Discord webhook is used by the trends subsystem.
func (p *Publisher) PublishTrendDigest(ctx context.Context, description string, topics []string) error {
	return p.Publish(ctx, model.News{
		Source:      "Tech Trends",
		Title:       "TECH TRENDS  |  Radar de tecnologia",
		Description: description,
		URL:         "https://github.com/trending",
		GUID:        "misters-news-tech-trends",
		PublishedAt: time.Now().UTC(),
		Language:    "pt-BR",
		SourceType:  "trend-monitor",
		Category:    "general",
		Tags:        topics,
		Priority:    "high",
		Score:       100,
	})
}
