package collector

import "testing"

func TestClean(t *testing.T) {
	got := clean(`<div>Olá <b>mundo</b><script>alert(1)</script></div>`)
	if got != "Olá mundo" { t.Fatalf("clean()=%q", got) }
}
