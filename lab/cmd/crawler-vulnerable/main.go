// Crawler VULNERÁVEL de propósito. Use só contra o laboratório.
package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"

	"dio-agent/lab/internal/labdb"
)

const seed = "http://127.0.0.1:8081/"

var (
	titleRe = regexp.MustCompile(`(?is)<title>(.*?)</title>`)
	linkRe  = regexp.MustCompile(`(?i)href="([^"]+)"`)
	emailRe = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
)

func main() {
	db, err := labdb.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	queue := []string{seed}
	visited := map[string]bool{}

	for len(queue) > 0 {
		pageURL := queue[0]
		queue = queue[1:]
		if visited[pageURL] {
			continue
		}
		visited[pageURL] = true

		links, err := crawl(db, pageURL)
		if err != nil {
			fmt.Println("erro:", err)
			continue
		}
		queue = append(queue, links...)
	}
	fmt.Println("páginas visitadas:", len(visited))
}

func crawl(db *sql.DB, pageURL string) ([]string, error) {
	resp, err := http.Get(pageURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	fmt.Printf("\n%s (%d bytes)\n", resp.Request.URL, len(body))

	title := ""
	if match := titleRe.FindSubmatch(body); match != nil {
		title = string(match[1])
	}
	email := string(emailRe.Find(body))

	query := "INSERT INTO pages (url, title, email) VALUES ('" + pageURL + "', '" + title + "', '" + email + "')"
	if _, err := db.Exec(query); err != nil {
		return nil, err
	}

	var links []string
	for _, match := range linkRe.FindAllSubmatch(body, -1) {
		link, err := resp.Request.URL.Parse(string(match[1]))
		if err != nil {
			continue
		}
		links = append(links, withoutFragment(link))
	}
	return links, nil
}

func withoutFragment(u *url.URL) string {
	u.Fragment = ""
	return u.String()
}
