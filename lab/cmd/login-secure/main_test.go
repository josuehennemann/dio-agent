package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"dio-agent/lab/internal/labdb"
)

func TestUsernameGoesAsParameter(t *testing.T) {
	const username = "admin' --"
	var output bytes.Buffer
	labdb.Output = &output
	t.Cleanup(func() { labdb.Output = os.Stdout })

	db, err := labdb.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if ok, err := authenticate(db, username, "x"); ok || err != nil {
		t.Fatalf("aceito = %v, erro = %v", ok, err)
	}
	query, params, _ := strings.Cut(output.String(), "\n")
	if strings.Contains(query, username) || !strings.Contains(params, username) {
		t.Errorf("o usuário não foi como parâmetro:\n%s", output.String())
	}
}

func TestCheckPassword(t *testing.T) {
	salt := []byte("sal-de-teste-123")
	hash, err := hashPassword("senha-certa", salt)
	if err != nil {
		t.Fatal(err)
	}
	for password, want := range map[string]bool{"senha-certa": true, "senha-errada": false, "": false} {
		got, err := checkPassword(password, salt, hash)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("senha %q: aceita = %v, esperado %v", password, got, want)
		}
	}
}
