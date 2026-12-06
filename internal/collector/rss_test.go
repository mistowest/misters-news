package collector

import (
 "context"
 "encoding/xml"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"

 "github.com/mistowest/misters-news/internal/model"
)

func TestClean(t *testing.T) {
 got := clean(`<div>Olá <b>mundo</b><script>alert(1)</script></div>`)
 if got != "Olá mundo" { t.Fatalf("clean()=%q", got) }
}

func TestImageFromOpenGraph(t *testing.T) {
 html := `<html><head><meta property="og:image" content="/media/capa.jpg"></head></html>`
 got := imageFromHTML(html, "https://example.com/noticia/1")
 want := "https://example.com/media/capa.jpg"
 if got != want { t.Fatalf("imageFromHTML()=%q, want %q", got, want) }
}

func TestImageFromFeedHTML(t *testing.T) {
 html := `<div><img alt="capa" src="https://cdn.example.com/story.png"></div>`
 got := imageFromHTML(html, "https://example.com/feed")
 want := "https://cdn.example.com/story.png"
 if got != want { t.Fatalf("imageFromHTML()=%q, want %q", got, want) }
}

func TestMediaURLOnlyAcceptsImages(t *testing.T) {
 items := []mediaImage{
  {URL:"https://cdn.example.com/video.mp4", Medium:"video"},
  {URL:"https://cdn.example.com/cover.webp", Type:"image/webp"},
 }
 got := mediaURL(items)
 if !strings.HasSuffix(got, "cover.webp") { t.Fatalf("mediaURL()=%q, expected image URL", got) }
}

func TestFetchParsesISO88591XML(t *testing.T) {
 document := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>" +
  "<rss version=\"2.0\"><channel><item>" +
  "<title>Caf\xe9 com tecnologia</title>" +
  "<link>https://example.com/news/1</link>" +
  "<description>Not\xedcia em portugu\xeas</description>" +
  "<pubDate>Fri, 05 Dec 2025 10:00:00 +0000</pubDate>" +
  "</item></channel></rss>"
 var feed feedXML
 decoder := xml.NewDecoder(strings.NewReader(document))
 decoder.CharsetReader = xmlCharsetReader
 if err := decoder.Decode(&feed); err != nil {
  t.Fatalf("Decode() error = %v", err)
 }
 if got, want := feed.Channel.Items[0].Title, "Café com tecnologia"; got != want {
  t.Fatalf("title = %q, want %q", got, want)
 }
 if got, want := feed.Channel.Items[0].Description, "Notícia em português"; got != want {
  t.Fatalf("description = %q, want %q", got, want)
 }
}

func TestXMLCharsetReaderRejectsUnknownEncoding(t *testing.T) {
 if _, err := xmlCharsetReader("unknown-charset", strings.NewReader("x")); err == nil {
  t.Fatal("expected unsupported charset error")
 }
}


func TestFetchRetriesTransientServerFailure(t *testing.T) {
 attempts := 0
 server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  attempts++
  if attempts == 1 {
   http.Error(w, "temporary upstream failure", http.StatusServiceUnavailable)
   return
  }
  w.Header().Set("Content-Type", "application/rss+xml")
  _, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><item><title>Recovered feed</title><link>https://example.com/story</link></item></channel></rss>`))
 }))
 defer server.Close()

 collector := New(2 * time.Second)
 items, err := collector.Fetch(context.Background(), model.Source{Name: "retry-test", URL: server.URL})
 if err != nil { t.Fatalf("Fetch() error = %v", err) }
 if attempts != 2 { t.Fatalf("request attempts = %d, want 2", attempts) }
 if len(items) != 1 || items[0].Title != "Recovered feed" {
  t.Fatalf("unexpected parsed items: %#v", items)
 }
}

func TestFetchDoesNotRetryForbiddenResponse(t *testing.T) {
 attempts := 0
 server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  attempts++
  http.Error(w, "forbidden", http.StatusForbidden)
 }))
 defer server.Close()

 collector := New(2 * time.Second)
 _, err := collector.Fetch(context.Background(), model.Source{Name: "forbidden-test", URL: server.URL})
 if err == nil { t.Fatal("Fetch() expected HTTP 403 error") }
 if attempts != 1 { t.Fatalf("request attempts = %d, want 1", attempts) }
}
