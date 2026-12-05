package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/mistowest/misters-news/internal/model"
)

const (
	maxTitleUnits       = 250
	maxDescriptionUnits = 3000
	maxAuthorUnits      = 200
	maxFooterUnits      = 500
	maxFieldValueUnits  = 900
)

type Publisher struct {
	webhook   string
	client    *http.Client
	interval  time.Duration
	lastSent  time.Time
}

func New(webhook string, timeout, interval time.Duration) *Publisher {
	return &Publisher{
		webhook:  webhook,
		client:   &http.Client{Timeout: timeout},
		interval: interval,
	}
}

type embed struct {
	Title       string       `json:"title"`
	URL         string       `json:"url"`
	Description string       `json:"description,omitempty"`
	Color       int          `json:"color"`
	Author      author       `json:"author"`
	Footer      footer       `json:"footer"`
	Fields      []embedField `json:"fields,omitempty"`
	Image       *embedImage  `json:"image,omitempty"`
	Timestamp   string       `json:"timestamp,omitempty"`
}

type embedImage struct {
	URL string `json:"url"`
}

type author struct {
	Name string `json:"name"`
}

type embedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type footer struct {
	Text string `json:"text"`
}

type payload struct {
	Embeds []embed `json:"embeds"`
}

var categoryNames = map[string]string{
	"general": "Tecnologia geral", "cybersecurity": "Cibersegurança",
	"ai": "Inteligência artificial", "development": "Desenvolvimento",
	"infrastructure": "Infraestrutura", "linux": "Linux e open source",
	"hardware": "Hardware", "science": "Ciência e engenharia",
	"geotechnology": "Geotecnologia", "mobile": "Dispositivos móveis",
	"startups": "Startups e negócios", "telecom": "Telecomunicações",
	"privacy": "Privacidade e direitos digitais", "data": "Dados e bancos de dados",
	"gaming": "Games e desenvolvimento de jogos", "space": "Espaço e exploração espacial",
	"robotics": "Robótica e automação",
}

var categoryColors = map[string]int{
	"general": 0x5865F2, "cybersecurity": 0xD83C3E, "ai": 0x8B5CF6,
	"development": 0x2D9CDB, "infrastructure": 0x64748B, "linux": 0xD6A52A,
	"hardware": 0xE67E22, "science": 0x16A085, "geotechnology": 0x2E8B57,
	"mobile": 0x3B82F6, "startups": 0xEC4899, "telecom": 0x0891B2,
	"privacy": 0x7C3AED, "data": 0x0D9488, "gaming": 0xDB2777,
	"space": 0x4338CA, "robotics": 0x65A30D,
}

var languageLabels = map[string]string{
	"pt-BR": "🇧🇷 Português (Brasil)",
	"en":    "🇺🇸 English",
	"es":    "🇪🇸 Español",
	"other": "🌐 Idioma não identificado",
}

func languageLabel(language string) string {
	if label := languageLabels[language]; label != "" {
		return label
	}
	return "🌐 " + strings.ToUpper(language)
}

func categoryLabel(category string) string {
	if label := categoryNames[category]; label != "" {
		return label
	}
	return category
}

func priorityLabel(priority string) string {
	switch priority {
	case "critical":
		return "🔴 CRÍTICA"
	case "high":
		return "🟠 ALTA"
	default:
		return "🟢 NORMAL"
	}
}

// discordUnits counts UTF-16 code units, a conservative measure for Discord's
// character limits that also accounts for supplementary-plane emoji.
func discordUnits(value string) int {
	return len(utf16.Encode([]rune(value)))
}

// truncateDiscord limits text without splitting UTF-8 characters or exceeding
// the requested Discord UTF-16 character budget.
func truncateDiscord(value string, limit int) string {
	value = strings.TrimSpace(strings.ToValidUTF8(value, "�"))
	if limit <= 0 || value == "" {
		return ""
	}
	if discordUnits(value) <= limit {
		return value
	}

	const suffix = "…"
	suffixUnits := discordUnits(suffix)
	if limit <= suffixUnits {
		runes := []rune(value)
		for len(runes) > 0 {
			candidate := string(runes[:len(runes)-1])
			if discordUnits(candidate) <= limit {
				return candidate
			}
			runes = runes[:len(runes)-1]
		}
		return ""
	}

	budget := limit - suffixUnits
	var result strings.Builder
	units := 0
	for _, r := range value {
		runeUnits := 1
		if r > 0xFFFF {
			runeUnits = 2
		}
		if units+runeUnits > budget {
			break
		}
		result.WriteRune(r)
		units += runeUnits
	}
	return strings.TrimRight(result.String(), " \t\n\r") + suffix
}

func validImageURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && u.Host != "" && (u.Scheme == "https" || u.Scheme == "http")
}

func (p *Publisher) Publish(ctx context.Context, n model.News) error {
	if !p.lastSent.IsZero() && p.interval > 0 {
		wait := time.Until(p.lastSent.Add(p.interval))
		if wait > 0 {
			timer := time.NewTimer(wait)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
	}

	fields := []embedField{
		{Name: "IDIOMA", Value: truncateDiscord(languageLabel(n.Language), 100), Inline: true},
		{Name: "PRIORIDADE", Value: priorityLabel(n.Priority), Inline: true},
		{Name: "RELEVÂNCIA", Value: truncateDiscord(fmt.Sprintf("%d/100", n.Score), 20), Inline: true},
	}
	if len(n.Tags) > 0 {
		tags := truncateDiscord(strings.Join(n.Tags, " · "), maxFieldValueUnits)
		if tags != "" {
			fields = append(fields, embedField{Name: "ASSUNTOS RELACIONADOS", Value: tags})
		}
	}

	color := categoryColors[n.Category]
	if color == 0 {
		color = 0x5865F2
	}

	e := embed{
		Title:       truncateDiscord(n.Title, maxTitleUnits),
		URL:         n.URL,
		Description: truncateDiscord(n.Description, maxDescriptionUnits),
		Color:       color,
		Author:      author{Name: truncateDiscord("MISTERS NEWS  /  "+strings.ToUpper(categoryLabel(n.Category)), maxAuthorUnits)},
		Footer:      footer{Text: truncateDiscord(fmt.Sprintf("FONTE  %s  •  %s", n.Source, strings.ToUpper(n.SourceType)), maxFooterUnits)},
		Fields:      fields,
	}
	if validImageURL(n.ImageURL) {
		e.Image = &embedImage{URL: n.ImageURL}
	}
	if !n.PublishedAt.IsZero() {
		e.Timestamp = n.PublishedAt.UTC().Format(time.RFC3339)
	}

	body, err := json.Marshal(payload{Embeds: []embed{e}})
	if err != nil {
		return err
	}

	for attempt := 0; attempt < 8; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.webhook, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := p.client.Do(req)
		if err != nil {
			return err
		}
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			p.lastSent = time.Now()
			return nil
		}
		if resp.StatusCode != http.StatusTooManyRequests {
			return fmt.Errorf("Discord webhook HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(responseBody)))
		}

		delay := retryDelay(resp.Header.Get("Retry-After"), responseBody)
		if delay < time.Second {
			delay = time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return fmt.Errorf("Discord continuou retornando HTTP 429 após 8 tentativas")
}

func retryDelay(header string, body []byte) time.Duration {
	if v, err := strconv.ParseFloat(strings.TrimSpace(header), 64); err == nil && v >= 0 {
		return time.Duration(v * float64(time.Second))
	}
	var data struct {
		RetryAfter float64 `json:"retry_after"`
	}
	if json.Unmarshal(body, &data) == nil && data.RetryAfter > 0 {
		return time.Duration(data.RetryAfter * float64(time.Second))
	}
	return 5 * time.Second
}

var _ = utf8.RuneCountInString
