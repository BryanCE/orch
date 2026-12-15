package store

import (
	"context"
	"database/sql"
	"strings"
)

type statement struct {
	text string
	args []any
}

func stmt(text string, args ...any) statement {
	return statement{text: text, args: args}
}

func (s statement) and(text string, args ...any) statement {
	s.text += text
	s.args = append(s.args, args...)
	return s
}

type scanRow = func(dest ...any) error

// sqlRunner is database/sql's statement set, which *sql.DB and *sql.Tx have. Only the connection and the
// direct runner spread a statement's text and values into it.
type sqlRunner interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// failedScan is the scan of a row that could not be read: every scan answers err.
func failedScan(err error) scanRow { return func(...any) error { return err } }

type rowReader[T any] func(scanRow) (T, error)

type cells = []any

// placeholders is the list of count SQL placeholders: "?,?,?".
func placeholders(count int) string { return strings.TrimRight(strings.Repeat("?,", count), ",") }

// joinStatements is the parts in order, separated by sep, with their values in the same order.
func joinStatements(parts []statement, sep string) statement {
	var joined statement
	for i, part := range parts {
		if i > 0 {
			joined = joined.and(sep)
		}
		joined = joined.and(part.text, part.args...)
	}
	return joined
}

// withColumns is scan with columns read after the ones it reads.
func withColumns(scan scanRow, columns ...any) scanRow {
	return func(dest ...any) error { return scan(append(dest, columns...)...) }
}

// tuple is a list of placeholders with values bound to them in order: ?,?.
func tuple(values ...any) statement { return stmt(placeholders(len(values)), values...) }

// inList is a parenthesized list of placeholders with the values bound to them in order: (?,?).
func inList[T any](values []T) statement {
	args := make([]any, len(values))
	for i, value := range values {
		args[i] = value
	}
	list := tuple(args...)
	return stmt("("+list.text+")", list.args...)
}
