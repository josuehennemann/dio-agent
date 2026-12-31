// Crawler com as defesas da skill crawler-security-review.
package main

import (
	"fmt"
	"log"

	"dio-agent/lab/internal/labdb"
)

const (
	seed = "http://127.0.0.1:8081/"

	// Única exceção ao bloqueio de IPs internos, porque o site do laboratório
	// roda na própria máquina. Fora do laboratório, deixe vazio.
	labAddr = "127.0.0.1:8081"
)

func main() {
	db, err := labdb.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	c, err := newCrawler(seed, labAddr, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("páginas visitadas:", c.run())
}
