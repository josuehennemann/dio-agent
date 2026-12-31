package main

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

const (
	maxPages     = 20
	maxDepth     = 3
	maxRedirects = 3
	maxBody      = 1024 * 1024 // vale para o corpo já descompactado
	timeout      = 5 * time.Second
)

var (
	titleRe = regexp.MustCompile(`(?is)<title>(.*?)</title>`)
	linkRe  = regexp.MustCompile(`(?i)href="([^"]+)"`)
)

type target struct {
	url   *url.URL
	depth int
}

type crawler struct {
	seed   *url.URL
	client *http.Client
	db     *sql.DB
}

func newCrawler(seed, labAddr string, db *sql.DB) (*crawler, error) {
	seedURL, err := url.Parse(seed)
	if err != nil {
		return nil, err
	}
	c := &crawler{seed: seedURL, db: db}
	c.client = &http.Client{
		Timeout:       timeout,
		Transport:     safeTransport(labAddr),
		CheckRedirect: c.checkRedirect,
	}
	return c, nil
}

// run percorre o site e devolve quantas páginas tentou visitar.
func (c *crawler) run() int {
	queue := []target{{c.seed, 0}}
	visited := map[string]bool{}

	for len(queue) > 0 && len(visited) < maxPages {
		t := queue[0]
		queue = queue[1:]
		if visited[t.url.String()] {
			continue
		}
		visited[t.url.String()] = true

		links, err := c.crawl(t.url)
		if err != nil {
			fmt.Println("\nbloqueado:", err)
			continue
		}
		if t.depth == maxDepth {
			continue
		}
		for _, link := range links {
			queue = append(queue, target{link, t.depth + 1})
		}
	}
	return len(visited)
}

func (c *crawler) crawl(pageURL *url.URL) ([]*url.URL, error) {
	resp, err := c.client.Get(pageURL.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := readHTML(resp)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", pageURL, err)
	}
	fmt.Printf("\n%s (%d bytes)\n", resp.Request.URL, len(body))

	// Só o necessário é guardado: o e-mail da página de contato fica de fora.
	if err := c.save(pageURL.String(), findTitle(body)); err != nil {
		return nil, err
	}
	return c.findLinks(resp.Request.URL, body), nil
}

func (c *crawler) save(pageURL, title string) error {
	_, err := c.db.Exec("INSERT INTO pages (url, title) VALUES (?, ?)", pageURL, title)
	return err
}

// inScope aceita só o mesmo esquema, host e porta da página inicial.
func (c *crawler) inScope(u *url.URL) bool {
	return u.Scheme == c.seed.Scheme && u.Host == c.seed.Host
}

func (c *crawler) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects {
		return errors.New("redirecionamentos demais")
	}
	if !c.inScope(req.URL) {
		return errors.New("redirecionamento para fora do escopo")
	}
	return nil
}

func (c *crawler) findLinks(base *url.URL, body []byte) []*url.URL {
	var links []*url.URL
	for _, match := range linkRe.FindAllSubmatch(body, -1) {
		link, err := base.Parse(string(match[1]))
		if err != nil || !c.inScope(link) {
			continue
		}
		link.Fragment = ""
		links = append(links, link)
	}
	return links
}

func findTitle(body []byte) string {
	match := titleRe.FindSubmatch(body)
	if match == nil {
		return ""
	}
	return string(match[1])
}

func readHTML(resp *http.Response) ([]byte, error) {
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status inesperado: %d", resp.StatusCode)
	}
	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || mediaType != "text/html" {
		return nil, errors.New("o conteúdo não é HTML")
	}
	// Lê um byte além do limite para saber se a resposta passou dele.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxBody {
		return nil, errors.New("resposta maior que o limite")
	}
	return body, nil
}
