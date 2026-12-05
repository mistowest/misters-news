package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/mistowest/misters-news/internal/trends"
)

func TestTrendSnapshotsAndReportSchedule(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "trends.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	before, err := store.LatestTrendScores()
	if err != nil {
		t.Fatalf("read empty trend history: %v", err)
	}
	if len(before) != 0 {
		t.Fatalf("expected empty history, got %v", before)
	}

	now := time.Now().UTC()
	items := []trends.Topic{{
		Name: "AI Agents", Category: "ai", Score: 87, Mentions: 5,
		Sources: []string{"GitHub Trending", "Hacker News"}, Summary: "Agent frameworks",
		URL: "https://example.com/agents", Observed: now,
	}}
	if err := store.SaveTrendSnapshot(items); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}
	after, err := store.LatestTrendScores()
	if err != nil {
		t.Fatalf("read saved trend history: %v", err)
	}
	if after["AI Agents"] != 87 {
		t.Fatalf("expected score 87, got %v", after)
	}

	due, err := store.TrendReportDue(6 * time.Hour)
	if err != nil || !due {
		t.Fatalf("first report should be due: due=%v err=%v", due, err)
	}
	if err := store.MarkTrendReportPublished(); err != nil {
		t.Fatalf("mark report: %v", err)
	}
	due, err = store.TrendReportDue(6 * time.Hour)
	if err != nil || due {
		t.Fatalf("report should not be due again immediately: due=%v err=%v", due, err)
	}
}
