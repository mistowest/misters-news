package collector

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/mistowest/misters-news/internal/model"
)

var (
	reScript = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reStyle = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reTags = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpace = regexp.MustCompile(`\s+`)
)

type Collector struct { client *http.Client }

func New(timeout time.Duration) *Collector {
	return &Collector{client: &http.Client{Timeout: timeout}}
}

type feedXML struct {
	Channel struct { Items []rssItem `xml:"item"` } `xml:"channel"`
	Items []rssItem `xml:"item"`
	Entries []atomEntry `xml:"entry"`
}
type rssItem struct {
	Title string `xml:"title"`
	Description string `xml:"description"`
	Content string `xml:"encoded"`
	Link string `xml:"link"`
	GUID string `xml:"guid"`
	PubDate string `xml:"pubDate"`
	Date string `xml:"date"`
}
type atomEntry struct {
	Title string `xml:"title"`
	Summary string `xml:"summary"`
	Content string `xml:"content"`
	ID string `xml:"id"`
	Updated string `xml:"updated"`
	Published string `xml:"published"`
	Links []atomLink `xml:"link"`
}
type atomLink struct { Href string `xml:"href,attr"`; Rel string `xml:"rel,attr"` }

func (c *Collector) Fetch(ctx context.Context, source model.Source) ([]model.News, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
	if err != nil { return nil, err }
	req.Header.Set("User-Agent", "MisTers-News/1.0 (+https://github.com/mistowest/misters-news)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml")
	resp, err := c.client.Do(req)
	if err != nil { return nil, fmt.Errorf("%s: %w", source.Name, err) }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 { return nil, fmt.Errorf("%s: HTTP %d", source.Name, resp.StatusCode) }
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil { return nil, err }
	var feed feedXML
	if err := xml.Unmarshal(body, &feed); err != nil { return nil, fmt.Errorf("%s: RSS/Atom inválido: %w", source.Name, err) }
	items := feed.Channel.Items
	if len(items) == 0 { items = feed.Items }
	out := make([]model.News, 0, len(items)+len(feed.Entries))
	for _, item := range items {
		link := strings.TrimSpace(item.Link)
		if link == "" { link = strings.TrimSpace(item.GUID) }
		desc := item.Content; if desc == "" { desc = item.Description }
		pub := parseDate(first(item.PubDate, item.Date))
		out = append(out, model.News{Source:source.Name, Title:clean(item.Title), Description:clean(desc), URL:normalizeURL(link, source.URL), GUID:first(item.GUID, link), PublishedAt:pub})
	}
	for _, entry := range feed.Entries {
		link := entry.ID
		for _, l := range entry.Links { if l.Rel == "" || l.Rel == "alternate" { if l.Href != "" { link = l.Href; break } } }
		pub := parseDate(first(entry.Published, entry.Updated))
		out = append(out, model.News{Source:source.Name, Title:clean(entry.Title), Description:clean(first(entry.Summary, entry.Content)), URL:normalizeURL(link, source.URL), GUID:first(entry.ID, link), PublishedAt:pub})
	}
	valid := out[:0]
	for _, n := range out { if n.Title != "" && n.URL != "" { if n.PublishedAt.IsZero() { n.PublishedAt = time.Now().UTC() }; valid = append(valid,n) } }
	return valid, nil
}

func clean(s string) string {
	s = reScript.ReplaceAllString(s, " ")
	s = reStyle.ReplaceAllString(s, " ")
	s = reTags.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(s, " "))
}
func normalizeURL(raw, base string) string {
	u, err := url.Parse(strings.TrimSpace(raw)); if err != nil { return "" }
	if !u.IsAbs() { b, e := url.Parse(base); if e != nil { return "" }; u = b.ResolveReference(u) }
	if u.Scheme != "http" && u.Scheme != "https" { return "" }
	return u.String()
}
func parseDate(s string) time.Time {
	s = strings.TrimSpace(s); if s == "" { return time.Time{} }
	layouts := []string{time.RFC1123Z,time.RFC1123,time.RFC3339,time.RFC3339Nano,"2006-01-02T15:04:05Z07:00","2006-01-02"}
	for _, layout := range layouts { if t,e := time.Parse(layout,s); e == nil { return t.UTC() } }
	return time.Time{}
}
func first(values ...string) string { for _, v := range values { if strings.TrimSpace(v) != "" { return v } }; return "" }
