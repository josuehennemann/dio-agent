// Login corrigido: consulta parametrizada e senha guardada como hash.
package main

import (
	"bufio"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	"dio-agent/lab/internal/labdb"
)

const (
	hashIterations = 600_000
	hashLength     = 32
)

func main() {
	db, err := labdb.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	input := bufio.NewScanner(os.Stdin)
	username := ask(input, "Usuário: ")
	password := ask(input, "Senha: ")

	ok, err := authenticate(db, username, password)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("login aceito:", ok)
}

func authenticate(db *sql.DB, username, password string) (bool, error) {
	var salt, hash []byte
	err := db.QueryRow("SELECT salt, password_hash FROM users WHERE username = ?", username).Scan(&salt, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return checkPassword(password, salt, hash)
}

func checkPassword(password string, salt, hash []byte) (bool, error) {
	got, err := hashPassword(password, salt)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, hash) == 1, nil
}

func hashPassword(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, hashIterations, hashLength)
}

func ask(input *bufio.Scanner, label string) string {
	fmt.Print(label)
	input.Scan()
	return input.Text()
}
