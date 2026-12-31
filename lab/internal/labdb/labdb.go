// Package labdb é um banco de mentira para o laboratório.
//
// O Go traz a interface database/sql, mas nenhum driver de banco. Para não
// depender de terceiros, este driver só imprime o que seria enviado ao banco:
// o texto do SQL e os parâmetros. Nada é executado.
package labdb

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"os"
)

const maxPrinted = 160

// Output recebe o SQL impresso. Os testes trocam para conferir o comando.
var Output io.Writer = os.Stdout

func init() {
	sql.Register("labdb", labDriver{})
}

// Open devolve uma conexão com o banco de mentira.
func Open() (*sql.DB, error) {
	return sql.Open("labdb", "")
}

type labDriver struct{}

func (labDriver) Open(string) (driver.Conn, error) { return conn{}, nil }

type conn struct{}

func (conn) Prepare(query string) (driver.Stmt, error) { return stmt{query}, nil }
func (conn) Close() error                              { return nil }
func (conn) Begin() (driver.Tx, error)                 { return nil, errors.New("labdb: sem suporte a transação") }

type stmt struct{ query string }

func (stmt) Close() error  { return nil }
func (stmt) NumInput() int { return -1 }

func (s stmt) Exec(args []driver.Value) (driver.Result, error) {
	s.print(args)
	return driver.RowsAffected(1), nil
}

// Query nunca encontra nada, porque não existe banco de verdade.
func (s stmt) Query(args []driver.Value) (driver.Rows, error) {
	s.print(args)
	return noRows{}, nil
}

func (s stmt) print(args []driver.Value) {
	fmt.Fprintln(Output, "  SQL:       ", shorten(s.query))
	for i, arg := range args {
		fmt.Fprintf(Output, "  parâmetro %d: %s\n", i+1, shorten(fmt.Sprintf("%q", fmt.Sprint(arg))))
	}
}

type noRows struct{}

func (noRows) Columns() []string         { return nil }
func (noRows) Close() error              { return nil }
func (noRows) Next([]driver.Value) error { return io.EOF }

func shorten(s string) string {
	if len(s) <= maxPrinted {
		return s
	}
	return fmt.Sprintf("%.*s... (%d bytes)", maxPrinted, s, len(s))
}
