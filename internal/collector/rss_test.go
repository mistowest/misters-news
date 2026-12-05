package collector

import (
 "strings"\n "encoding/xml"
 "testing"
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
