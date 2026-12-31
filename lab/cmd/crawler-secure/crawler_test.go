package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"dio-agent/lab/internal/labdb"
)

func startCrawler(t *testing.T, handler http.Handler) *crawler {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	db, err := labdb.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	c, err := newCrawler(server.URL+"/", server.Listener.Addr().String(), db)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func html(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, body)
	}
}

func TestDoesNotReachInternalService(t *testing.T) {
	reached := false
	internal := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer internal.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", html(`<a href="/news">a</a><a href="`+internal.URL+`">b</a>`))
	mux.Handle("/news", http.RedirectHandler(internal.URL, http.StatusFound))

	if got := startCrawler(t, mux).run(); got != 2 {
		t.Errorf("visitou %d páginas, esperado 2", got)
	}
	if reached {
		t.Error("o crawler alcançou o serviço interno")
	}
}

// Sem a exceção do laboratório, só a checagem de IP na conexão barra o acesso.
func TestBlocksInternalIPOnConnect(t *testing.T) {
	reached := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer server.Close()

	c, err := newCrawler(server.URL+"/", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.crawl(c.seed); err == nil {
		t.Error("aceitou conectar em um IP interno")
	}
	if reached {
		t.Error("o crawler alcançou o IP interno")
	}
}

func TestTitleGoesAsParameter(t *testing.T) {
	const title = "x'); DROP TABLE pages; --"
	var output bytes.Buffer
	labdb.Output = &output
	t.Cleanup(func() { labdb.Output = os.Stdout })

	c := startCrawler(t, html("<title>"+title+"</title>"))
	if _, err := c.crawl(c.seed); err != nil {
		t.Fatal(err)
	}
	query, params, _ := strings.Cut(output.String(), "\n")
	if strings.Contains(query, title) || !strings.Contains(params, title) {
		t.Errorf("o título não foi como parâmetro:\n%s", output.String())
	}
}

func TestStopsAtMaxDepth(t *testing.T) {
	trap := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		html(`<a href="`+r.URL.Path+`x">próximo</a>`)(w, r)
	})
	if got := startCrawler(t, trap).run(); got != maxDepth+1 {
		t.Errorf("visitou %d páginas, esperado %d", got, maxDepth+1)
	}
}

func TestStopsAtMaxPages(t *testing.T) {
	var links strings.Builder
	for i := range maxPages * 2 {
		fmt.Fprintf(&links, `<a href="/%d">x</a>`, i)
	}
	if got := startCrawler(t, html(links.String())).run(); got != maxPages {
		t.Errorf("visitou %d páginas, esperado %d", got, maxPages)
	}
}

func TestRejectsLargeBody(t *testing.T) {
	c := startCrawler(t, html(strings.Repeat("A", maxBody+1)))
	if _, err := c.crawl(c.seed); err == nil {
		t.Error("aceitou uma resposta maior que o limite")
	}
}

func TestCheckPublic(t *testing.T) {
	cases := map[string]bool{
		"8.8.8.8:443":            true,
		"127.0.0.1:80":           false,
		"10.0.0.1:80":            false,
		"169.254.169.254:80":     false,
		"100.64.0.1:80":          false,
		"0.0.0.0:80":             false,
		"192.0.0.1:80":           false,
		"198.18.0.1:80":          false,
		"240.0.0.1:80":           false,
		"[64:ff9b::7f00:1]:80":   false,
		"[2002:7f00:1::]:80":     false,
		"[::1]:80":               false,
		"[fc00::1]:80":           false,
		"[::ffff:127.0.0.1]:80":  false,
		"[2001:4860:4860::1]:80": true,
	}
	for address, public := range cases {
		if got := checkPublic(address) == nil; got != public {
			t.Errorf("%s: público = %v, esperado %v", address, got, public)
		}
	}
}
