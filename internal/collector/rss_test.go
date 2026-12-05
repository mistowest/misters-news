package collector

import (
 "strings"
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
