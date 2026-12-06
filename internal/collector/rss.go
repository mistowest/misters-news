package collector

import (
 "context"
 "encoding/xml"
 "unicode/utf8"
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
 reImage = regexp.MustCompile(`(?is)<img\b[^>]*?\bsrc\s*=\s*["']([^"']+)["']`)
 reMeta = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
 reAttr = regexp.MustCompile(`(?is)([a-z_:][-a-z0-9_:.]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
)

type Collector struct {
 client     *http.Client
 http1Client *http.Client
}

func New(timeout time.Duration) *Collector {
 // Keep the normal transport for HTTP/2, but retain an HTTP/1.1 fallback for
 // servers that terminate HTTP/2 streams incorrectly.
 http1Transport := &http.Transport{
  Proxy: http.ProxyFromEnvironment,
  TLSHandshakeTimeout: 10 * time.Second,
  IdleConnTimeout: 90 * time.Second,
  MaxIdleConns: 32,
  MaxIdleConnsPerHost: 4,
 }
 return &Collector{
  client: &http.Client{Timeout: timeout},
  http1Client: &http.Client{Timeout: timeout, Transport: http1Transport},
 }
}

// doFeedRequest retries transient network/server failures. HTTP 4xx responses
// other than 408, 425 and 429 are treated as permanent and are not retried.
func (c *Collector) doFeedRequest(ctx context.Context, req *http.Request) (*http.Response, error) {
 var lastErr error
 useHTTP1 := false
 for attempt := 0; attempt < 3; attempt++ {
  client := c.client
  if useHTTP1 { client = c.http1Client }
  response, err := client.Do(req.Clone(ctx))
  retry := false
  if err != nil {
   lastErr = err
   retry = true
   message := strings.ToLower(err.Error())
   if strings.Contains(message, "stream error") || strings.Contains(message, "internal_error") {
    useHTTP1 = true
   }
  } else if response.StatusCode == http.StatusRequestTimeout ||
   response.StatusCode == http.StatusTooEarly ||
   response.StatusCode == http.StatusTooManyRequests ||
   response.StatusCode >= http.StatusInternalServerError {
   lastErr = fmt.Errorf("HTTP %d", response.StatusCode)
   retry = true
   _ = response.Body.Close()
  } else {
   return response, nil
  }

  if !retry || attempt == 2 || ctx.Err() != nil { break }
  delay := time.Duration(attempt+1) * 500 * time.Millisecond
  timer := time.NewTimer(delay)
  select {
  case <-ctx.Done():
   timer.Stop()
   return nil, ctx.Err()
  case <-timer.C:
  }
 }
 return nil, lastErr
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
 Enclosure enclosure `xml:"enclosure"`
 MediaContent []mediaImage `xml:"http://search.yahoo.com/mrss/ content"`
 MediaThumbnail []mediaImage `xml:"http://search.yahoo.com/mrss/ thumbnail"`
}
type enclosure struct { URL string `xml:"url,attr"`; Type string `xml:"type,attr"` }
type mediaImage struct { URL string `xml:"url,attr"`; Type string `xml:"type,attr"`; Medium string `xml:"medium,attr"` }
type atomEntry struct {
 Title string `xml:"title"`
 Summary string `xml:"summary"`
 Content string `xml:"content"`
 ID string `xml:"id"`
 Updated string `xml:"updated"`
 Published string `xml:"published"`
 Links []atomLink `xml:"link"`
}
type atomLink struct { Href string `xml:"href,attr"`; Rel string `xml:"rel,attr"`; Type string `xml:"type,attr"` }

func (c *Collector) Fetch(ctx context.Context, source model.Source) ([]model.News, error) {
 req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
 if err != nil { return nil, err }
 req.Header.Set("User-Agent", "MisTers-News/1.0 (+https://github.com/mistowest/misters-news)")
 req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml")
 resp, err := c.doFeedRequest(ctx, req)
 if err != nil { return nil, fmt.Errorf("%s: %w", source.Name, err) }
 defer resp.Body.Close()
 if resp.StatusCode < 200 || resp.StatusCode >= 300 { return nil, fmt.Errorf("%s: HTTP %d", source.Name, resp.StatusCode) }
 body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
 if err != nil { return nil, err }
 var feed feedXML
 decoder := xml.NewDecoder(strings.NewReader(string(body)))
 decoder.CharsetReader = xmlCharsetReader
 if err := decoder.Decode(&feed); err != nil { return nil, fmt.Errorf("%s: RSS/Atom inválido: %w", source.Name, err) }
 items := feed.Channel.Items
 if len(items) == 0 { items = feed.Items }
 out := make([]model.News, 0, len(items)+len(feed.Entries))
 for _, item := range items {
  link := strings.TrimSpace(item.Link)
  if link == "" { link = strings.TrimSpace(item.GUID) }
  desc := item.Content
  if desc == "" { desc = item.Description }
  pub := parseDate(first(item.PubDate, item.Date))
  image := firstImage(enclosureImage(item.Enclosure), mediaURL(item.MediaContent), mediaURL(item.MediaThumbnail), imageFromHTML(desc, source.URL))
  out = append(out, model.News{Source:source.Name, Title:clean(item.Title), Description:clean(desc), URL:normalizeURL(link, source.URL), ImageURL:normalizeURL(image, source.URL), GUID:first(item.GUID, link), PublishedAt:pub})
 }
 for _, entry := range feed.Entries {
  link := entry.ID
  image := ""
  for _, l := range entry.Links {
   if strings.EqualFold(l.Rel, "enclosure") && strings.HasPrefix(strings.ToLower(l.Type), "image/") { image = first(image, l.Href) }
   if l.Rel == "" || l.Rel == "alternate" { if l.Href != "" { link = l.Href } }
  }
  pub := parseDate(first(entry.Published, entry.Updated))
  content := first(entry.Content, entry.Summary)
  image = first(image, imageFromHTML(content, source.URL))
  out = append(out, model.News{Source:source.Name, Title:clean(entry.Title), Description:clean(content), URL:normalizeURL(link, source.URL), ImageURL:normalizeURL(image, source.URL), GUID:first(entry.ID, link), PublishedAt:pub})
 }
 valid := out[:0]
 for _, n := range out { if n.Title != "" && n.URL != "" { if n.PublishedAt.IsZero() { n.PublishedAt = time.Now().UTC() }; valid = append(valid,n) } }
 return valid, nil
}

// FetchPageImage makes a short, bounded Open Graph lookup for a story without a feed image.
func (c *Collector) FetchPageImage(ctx context.Context, pageURL string) string {
 u, err := url.Parse(pageURL)
 if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" { return "" }
 lookupCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
 defer cancel()
 req, err := http.NewRequestWithContext(lookupCtx, http.MethodGet, pageURL, nil)
 if err != nil { return "" }
 req.Header.Set("User-Agent", "MisTers-News/1.0 (+https://github.com/mistowest/misters-news)")
 req.Header.Set("Accept", "text/html,application/xhtml+xml")
 client := &http.Client{Timeout: 2500*time.Millisecond, CheckRedirect: func(req *http.Request, via []*http.Request) error {
  if len(via) >= 3 { return fmt.Errorf("redirect limit") }
  if req.URL.Scheme != "http" && req.URL.Scheme != "https" { return fmt.Errorf("unsupported scheme") }
  return nil
 }}
 resp, err := client.Do(req)
 if err != nil { return "" }
 defer resp.Body.Close()
 if resp.StatusCode < 200 || resp.StatusCode >= 300 { return "" }
 if ct := strings.ToLower(resp.Header.Get("Content-Type")); ct != "" && !strings.Contains(ct, "html") { return "" }
 body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
 if err != nil { return "" }
 return normalizeURL(imageFromHTML(string(body), resp.Request.URL.String()), resp.Request.URL.String())
}

// xmlCharsetReader handles legacy encodings commonly declared by RSS publishers.
func xmlCharsetReader(label string, input io.Reader) (io.Reader, error) {
 normalized := strings.ToLower(strings.TrimSpace(label))
 switch normalized {
 case "utf-8", "utf8":
  return input, nil
 case "iso-8859-1", "iso8859-1", "latin1", "latin-1", "windows-1252", "cp1252":
  raw, err := io.ReadAll(input)
  if err != nil { return nil, err }
  runes := make([]rune, 0, len(raw))
  for _, b := range raw {
   r := rune(b)
   if normalized == "windows-1252" || normalized == "cp1252" {
    r = windows1252Rune(b)
   }
   runes = append(runes, r)
  }
  decoded := string(runes)
  if !utf8.ValidString(decoded) { return nil, fmt.Errorf("falha ao converter charset XML %q", label) }
  return strings.NewReader(decoded), nil
 default:
  return nil, fmt.Errorf("charset XML não suportado: %q", label)
 }
}

func windows1252Rune(b byte) rune {
 if b < 0x80 || b >= 0xA0 { return rune(b) }
 table := [...]rune{
  0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
  0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD,
  0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
  0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178,
 }
 return table[int(b-0x80)]
}

func firstImage(values ...string) string { return first(values...) }
func enclosureImage(item enclosure) string {
 if strings.HasPrefix(strings.ToLower(item.Type), "image/") { return item.URL }
 return ""
}
func mediaURL(values []mediaImage) string {
 for _, item := range values {
  if strings.HasPrefix(strings.ToLower(item.Type), "image/") || strings.EqualFold(item.Medium, "image") {
   if item.URL != "" { return item.URL }
  }
 }
 return ""
}
func imageFromHTML(raw, base string) string {
 for _, tag := range reMeta.FindAllString(raw, 40) {
  attrs := map[string]string{}
  for _, match := range reAttr.FindAllStringSubmatch(tag, -1) {
   value := first(match[2], match[3], match[4])
   attrs[strings.ToLower(match[1])] = html.UnescapeString(value)
  }
  property := strings.ToLower(first(attrs["property"], attrs["name"], attrs["itemprop"]))
  if property == "og:image" || property == "og:image:url" || property == "twitter:image" || property == "twitter:image:src" {
   if attrs["content"] != "" { return normalizeURL(attrs["content"], base) }
  }
 }
 if match := reImage.FindStringSubmatch(raw); len(match) > 1 { return normalizeURL(html.UnescapeString(match[1]), base) }
 return ""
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
