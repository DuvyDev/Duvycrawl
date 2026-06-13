package crawler

import (
	"testing"
	"time"
)

func TestParsePrefersPublishedTimeOverOldSidebarTime(t *testing.T) {
	body := []byte(`<!doctype html>
<html><head><title>Noticias Uruguay</title></head><body>
<article>
<h1>Noticias Uruguay</h1>
<time itemprop="datePublished" datetime="2026-05-14T10:00:00Z">14 de mayo de 2026</time>
<p>Contenido suficiente para que readability tenga texto y para que el parser no descarte la pagina por contenido corto.</p>
</article>
<aside><time datetime="2023-01-01T00:00:00Z">vieja</time></aside>
</body></html>`)

	parsed, err := NewParser().Parse(body, "text/html; charset=utf-8", "https://example.com/2026/05/14/noticias-uruguay")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	if !parsed.PublishedAt.Equal(want) {
		t.Fatalf("PublishedAt = %s, want %s", parsed.PublishedAt, want)
	}
}

func TestParseDateFromURLFallback(t *testing.T) {
	body := []byte(`<!doctype html>
<html><head><title>Noticias Uruguay</title></head><body>
<article><h1>Noticias Uruguay</h1><p>Contenido sin meta fecha pero con fecha en URL.</p></article>
</body></html>`)

	parsed, err := NewParser().Parse(body, "text/html; charset=utf-8", "https://example.com/2026/05/14/noticias-uruguay")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC)
	if !parsed.PublishedAt.Equal(want) {
		t.Fatalf("PublishedAt = %s, want %s", parsed.PublishedAt, want)
	}
}
