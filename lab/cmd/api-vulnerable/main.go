// Cliente de API VULNERÁVEL de propósito. Use só contra o laboratório.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"dio-agent/lab/internal/labdb"
)

const (
	baseURL = "http://127.0.0.1:8081/enrich/"
	apiKey  = "chave-falsa-de-laboratorio"
)

type company struct {
	Name        string `json:"name"`
	CreditLimit int64  `json:"credit_limit"`
}

func main() {
	db, err := labdb.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	for _, scenario := range []string{"normal", "sqli", "invalid", "redirect", "slow", "bomb"} {
		start := time.Now()
		fmt.Printf("\n[%s]\n", scenario)
		if err := enrich(db, scenario); err != nil {
			fmt.Println("  erro:", err)
		}
		fmt.Printf("  tempo: %.1fs\n", time.Since(start).Seconds())
	}
}

func enrich(db *sql.DB, scenario string) error {
	req, err := http.NewRequest(http.MethodPost, baseURL+scenario, strings.NewReader(`{"document":"00.000.000/0001-00"}`))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var c company
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		return err
	}

	query := fmt.Sprintf("INSERT INTO companies (name, credit_limit) VALUES ('%s', %d)", c.Name, c.CreditLimit)
	_, err = db.Exec(query)
	return err
}
