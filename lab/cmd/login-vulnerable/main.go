// Login VULNERÁVEL de propósito: monta o SQL juntando o que a pessoa digitou.
package main

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	"dio-agent/lab/internal/labdb"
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
	query := "SELECT id FROM users WHERE username = '" + username + "' AND password = '" + password + "'"

	var id int
	err := db.QueryRow(query).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func ask(input *bufio.Scanner, label string) string {
	fmt.Print(label)
	input.Scan()
	return input.Text()
}
