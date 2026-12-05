package publisher

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf16"
	"time"

	"github.com/mistowest/misters-news/internal/model"
)

func TestTruncateDiscordRespectsUTF16Limit(t *testing.T) {
	tests := []struct {
		name  string
		input string
		limit int
	}{
		{name: "plain text", input: strings.Repeat("a", 20), limit: 10},
		{name: "supplementary emoji", input: strings.Repeat("😀", 20), limit: 10},
		{name: "mixed unicode", input: "Notícia 🚀 com informação", limit: 12},
		{name: "invalid utf8", input: string([]byte{0xff, 0xfe, 'a'}), limit: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncateDiscord(tt.input, tt.limit)
			if units := len(utf16.Encode([]rune(got))); units > tt.limit {
				t.Fatalf("truncateDiscord returned %d UTF-16 units; limit is %d", units, tt.limit)
			}
		})
	}
}

func TestPublishKeepsEmbedWithinDiscordLimits(t *testing.T) {
	var received payload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode webhook payload: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	news := model.News{
		Title:       strings.Repeat("Título 🚀 ", 100),
		Description: strings.Repeat("Descrição extensa com conteúdo jornalístico. ", 200),
		URL:         "https://example.com/news",
		Source:      strings.Repeat("Fonte ", 200),
		SourceType:  "rss",
		Category:    strings.Repeat("categoria ", 100),
		Language:    strings.Repeat("idioma", 100),
		Tags:        []string{strings.Repeat("tag ", 500)},
		Priority:    "high",
		Score:       90,
		PublishedAt: time.Now(),
	}

	p := New(server.URL, time.Second, 0)
	if err := p.Publish(context.Background(), news); err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}
	if len(received.Embeds) != 1 {
		t.Fatalf("expected 1 embed, got %d", len(received.Embeds))
	}

	e := received.Embeds[0]
	checkLimit := func(name, value string, limit int) {
		t.Helper()
		if units := discordUnits(value); units > limit {
			t.Errorf("%s has %d UTF-16 units; limit is %d", name, units, limit)
		}
	}
	checkLimit("title", e.Title, 256)
	checkLimit("description", e.Description, 4096)
	checkLimit("author", e.Author.Name, 256)
	checkLimit("footer", e.Footer.Text, 2048)

	total := discordUnits(e.Title) + discordUnits(e.Description) +
		discordUnits(e.Author.Name) + discordUnits(e.Footer.Text)
	for i, field := range e.Fields {
		checkLimit("field name", field.Name, 256)
		checkLimit("field value", field.Value, 1024)
		total += discordUnits(field.Name) + discordUnits(field.Value)
	}
	if total > 6000 {
		t.Errorf("embed text totals %d UTF-16 units; Discord limit is 6000", total)
	}
}
