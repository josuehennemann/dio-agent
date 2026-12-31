package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	timeout        = 2 * time.Second
	maxBody        = 64 * 1024 // vale para o corpo já descompactado
	maxNameLength  = 100
	maxCreditLimit = 1_000_000
)

type company struct {
	Name        string `json:"name"`
	CreditLimit int64  `json:"credit_limit"`
}

type client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func newClient(baseURL, apiKey string) (*client, error) {
	if apiKey == "" {
		return nil, errors.New("defina a variável PARTNER_API_KEY")
	}
	if err := requireTLS(baseURL); err != nil {
		return nil, err
	}
	return &client{
		baseURL: baseURL,
		apiKey:  apiKey,
		http: &http.Client{
			Timeout: timeout,
			// Não segue redirecionamentos: eles levariam a chave e os dados juntos.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (c *client) fetch(path string) (company, error) {
	req, err := http.NewRequest(http.MethodPost, c.baseURL+path, strings.NewReader(`{"document":"00.000.000/0001-00"}`))
	if err != nil {
		return company{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return company{}, err
	}
	defer resp.Body.Close()

	return parseCompany(resp)
}

func parseCompany(resp *http.Response) (company, error) {
	if resp.StatusCode != http.StatusOK {
		return company{}, fmt.Errorf("status inesperado: %d", resp.StatusCode)
	}
	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return company{}, errors.New("o conteúdo não é JSON")
	}
	// Lê um byte além do limite para saber se a resposta passou dele.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return company{}, err
	}
	if len(body) > maxBody {
		return company{}, errors.New("resposta maior que o limite")
	}

	var c company
	if err := json.Unmarshal(body, &c); err != nil {
		return company{}, err
	}
	return c, c.validate()
}

// validate confere as regras de negócio. Ela não substitui a consulta
// parametrizada: um nome válido pode ter aspas.
func (c company) validate() error {
	if c.Name == "" || utf8.RuneCountInString(c.Name) > maxNameLength {
		return errors.New("nome vazio ou longo demais")
	}
	if c.CreditLimit < 0 || c.CreditLimit > maxCreditLimit {
		return fmt.Errorf("limite de crédito fora da faixa: %d", c.CreditLimit)
	}
	return nil
}

// requireTLS exige HTTPS. A exceção é o próprio computador, para o laboratório.
func requireTLS(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	ip := net.ParseIP(u.Hostname())
	isLab := u.Scheme == "http" && ip != nil && ip.IsLoopback()
	if u.Scheme != "https" && !isLab {
		return errors.New("a API precisa usar HTTPS")
	}
	return nil
}
