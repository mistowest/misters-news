package trends

import (
	"testing"
	"time"
)

func TestAggregateCombinesIndependentSources(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	items := []Signal{
		{Title: "New AI agents framework released", Source: "Hacker News", Popularity: 80, URL: "https://example.com/1"},
		{Title: "AI agent framework gains attention", Source: "GitHub Trending", Popularity: 90, URL: "https://example.com/2"},
		{Title: "Agentic systems are growing", Source: "Reddit", Popularity: 40, URL: "https://example.com/3"},
		{Title: "A new database engine", Source: "DEV Community", Popularity: 20},
	}
	got := aggregate(items, now)
	if len(got) != 2 {
		t.Fatalf("expected AI Agents and Databases topics, got %d", len(got))
	}
	if got[0].Name != "AI Agents" {
		t.Fatalf("unexpected topic: %s", got[0].Name)
	}
	if got[0].Mentions != 3 || len(got[0].Sources) != 3 {
		t.Fatalf("expected 3 mentions from 3 sources, got mentions=%d sources=%v", got[0].Mentions, got[0].Sources)
	}
	if got[0].Score < 1 || got[0].Score > 100 {
		t.Fatalf("score out of range: %d", got[0].Score)
	}
}

func TestClassifyRecognizesPostQuantumCryptography(t *testing.T) {
	got := classify("Post-quantum cryptography protects future communications")
	if got == nil || got.name != "Post-Quantum Cryptography" {
		t.Fatalf("expected post-quantum cryptography, got %#v", got)
	}
}

func TestPopularityIsBounded(t *testing.T) {
	if got := popularity(1e12); got != 100 {
		t.Fatalf("expected capped popularity 100, got %f", got)
	}
	if got := popularity(0); got <= 0 {
		t.Fatalf("expected a positive baseline, got %f", got)
	}
}
