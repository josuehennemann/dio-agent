package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"dio-agent/lab/internal/labdb"
)

func fetchFrom(t *testing.T, handler http.Handler) (company, error) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	c, err := newClient(server.URL+"/", "chave-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	return c.fetch("")
}

func reply(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}
}

func TestAcceptsValidResponse(t *testing.T) {
	got, err := fetchFrom(t, reply(`{"name":"Bar d'Ouro","credit_limit":10}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := (company{"Bar d'Ouro", 10}); got != want {
		t.Errorf("recebeu %+v, esperado %+v", got, want)
	}
}

func TestNameGoesAsParameter(t *testing.T) {
	const name = "X'); DROP TABLE companies; --"
	var output bytes.Buffer
	labdb.Output = &output
	t.Cleanup(func() { labdb.Output = os.Stdout })

	db, err := labdb.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := httptest.NewServer(reply(`{"name":"` + name + `","credit_limit":1}`))
	defer server.Close()
	partner, err := newClient(server.URL+"/", "chave-de-teste")
	if err != nil {
		t.Fatal(err)
	}

	if err := enrich(db, partner, ""); err != nil {
		t.Fatal(err)
	}
	query, params, _ := strings.Cut(output.String(), "\n")
	if strings.Contains(query, name) || !strings.Contains(params, name) {
		t.Errorf("o nome não foi como parâmetro:\n%s", output.String())
	}
}

func TestRejectsBadResponses(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"limite alto":     reply(`{"name":"A","credit_limit":999999999}`),
		"limite negativo": reply(`{"name":"A","credit_limit":-1}`),
		"sem nome":        reply(`{"credit_limit":1}`),
		"JSON inválido":   reply(`{`),
		"corpo grande":    reply(strings.Repeat(" ", maxBody) + `{"name":"A","credit_limit":1}`),
		"erro 500": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"name":"A","credit_limit":1}`)
		},
		"não é JSON": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `{"name":"A","credit_limit":1}`)
		},
	}
	for name, handler := range cases {
		t.Run(name, func(t *testing.T) {
			if got, err := fetchFrom(t, handler); err == nil {
				t.Errorf("aceitou a resposta: %.80v", got)
			}
		})
	}
}

func TestDoesNotLeakKeyOnRedirect(t *testing.T) {
	leaked := false
	attacker := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked = true }))
	defer attacker.Close()

	if _, err := fetchFrom(t, http.RedirectHandler(attacker.URL, http.StatusPermanentRedirect)); err == nil {
		t.Error("aceitou o redirecionamento")
	}
	if leaked {
		t.Error("os dados chegaram ao atacante")
	}
}

func TestTimesOut(t *testing.T) {
	slow := func(_ http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) // sem isto, o servidor não percebe a desistência
		select {
		case <-r.Context().Done():
		case <-time.After(3 * timeout):
		}
	}
	start := time.Now()
	if _, err := fetchFrom(t, http.HandlerFunc(slow)); err == nil {
		t.Error("não houve timeout")
	}
	if elapsed := time.Since(start); elapsed > 2*timeout {
		t.Errorf("demorou %s", elapsed)
	}
}

func TestNewClientRequirements(t *testing.T) {
	if _, err := newClient("https://api.example.com/", ""); err == nil {
		t.Error("aceitou chave vazia")
	}
	if _, err := newClient("http://api.example.com/", "k"); err == nil {
		t.Error("aceitou HTTP fora do laboratório")
	}
	if _, err := newClient("https://api.example.com/", "k"); err != nil {
		t.Error(err)
	}
}
