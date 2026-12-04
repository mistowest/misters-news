package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mistowest/misters-news/internal/model"
)

type Publisher struct {
	webhook string
	client *http.Client
	interval time.Duration
	lastSent time.Time
}

func New(webhook string, timeout, interval time.Duration) *Publisher {
	return &Publisher{webhook:webhook,client:&http.Client{Timeout:timeout},interval:interval}
}

type embed struct {
	Title string `json:"title"`
	URL string `json:"url"`
	Description string `json:"description,omitempty"`
	Color int `json:"color"`
	Footer footer `json:"footer"`
	Timestamp string `json:"timestamp,omitempty"`
}
type footer struct { Text string `json:"text"` }
type payload struct { Embeds []embed `json:"embeds"` }

func (p *Publisher) Publish(ctx context.Context, n model.News) error {
	if !p.lastSent.IsZero() && p.interval > 0 {
		wait := time.Until(p.lastSent.Add(p.interval))
		if wait > 0 { timer := time.NewTimer(wait); defer timer.Stop(); select { case <-ctx.Done(): return ctx.Err(); case <-timer.C: } }
	}
	color := 0x5865F2
	if isCritical(n.Title+" "+n.Description) { color = 0xED4245 }
	description := n.Description
	if len([]rune(description)) > 3500 { description = string([]rune(description)[:3497]) + "..." }
	title := n.Title
	if len([]rune(title)) > 250 { title = string([]rune(title)[:247]) + "..." }
	e := embed{Title:title,URL:n.URL,Description:description,Color:color,Footer:footer{Text:fmt.Sprintf("%s • %s",n.Source,n.Language)}}
	if !n.PublishedAt.IsZero() { e.Timestamp = n.PublishedAt.UTC().Format(time.RFC3339) }
	body, err := json.Marshal(payload{Embeds:[]embed{e}}); if err != nil { return err }
	for attempt := 0; attempt < 8; attempt++ {
		req, err := http.NewRequestWithContext(ctx,http.MethodPost,p.webhook,bytes.NewReader(body)); if err != nil { return err }
		req.Header.Set("Content-Type","application/json")
		resp, err := p.client.Do(req); if err != nil { return err }
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body,1<<20)); resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 { p.lastSent = time.Now(); return nil }
		if resp.StatusCode != http.StatusTooManyRequests { return fmt.Errorf("Discord webhook HTTP %d: %s",resp.StatusCode,strings.TrimSpace(string(responseBody))) }
		delay := retryDelay(resp.Header.Get("Retry-After"),responseBody)
		if delay < time.Second { delay = time.Second }
		timer := time.NewTimer(delay)
		select { case <-ctx.Done(): timer.Stop(); return ctx.Err(); case <-timer.C: }
	}
	return fmt.Errorf("Discord continuou retornando HTTP 429 após 8 tentativas")
}

func retryDelay(header string, body []byte) time.Duration {
	if v,err := strconv.ParseFloat(strings.TrimSpace(header),64); err == nil && v >= 0 { return time.Duration(v*float64(time.Second)) }
	var data struct { RetryAfter float64 `json:"retry_after"` }
	if json.Unmarshal(body,&data) == nil && data.RetryAfter > 0 { return time.Duration(data.RetryAfter*float64(time.Second)) }
	return 5*time.Second
}
func isCritical(s string) bool {
	s = strings.ToLower(s)
	for _, term := range []string{"critical vulnerability","zero-day","zero day","ransomware","data breach","vazamento de dados","falha crítica","vulnerabilidade crítica","ataque cibernético","exploit"} {
		if strings.Contains(s,term) { return true }
	}
	return false
}
