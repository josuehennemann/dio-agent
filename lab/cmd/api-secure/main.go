// Cliente de API com as defesas da skill api-consumption-review.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"dio-agent/lab/internal/labdb"
)

const baseURL = "http://127.0.0.1:8081/enrich/"

func main() {
	partner, err := newClient(baseURL, os.Getenv("PARTNER_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	db, err := labdb.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	for _, scenario := range []string{"normal", "sqli", "invalid", "redirect", "slow", "bomb"} {
		start := time.Now()
		fmt.Printf("\n[%s]\n", scenario)
		if err := enrich(db, partner, scenario); err != nil {
			fmt.Println("  bloqueado:", err)
		}
		fmt.Printf("  tempo: %.1fs\n", time.Since(start).Seconds())
	}
}

func enrich(db *sql.DB, partner *client, scenario string) error {
	c, err := partner.fetch(scenario)
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT INTO companies (name, credit_limit) VALUES (?, ?)", c.Name, c.CreditLimit)
	return err
}
