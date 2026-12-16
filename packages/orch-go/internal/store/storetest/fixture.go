// Package storetest builds store files for tests that need a file the store did not make.
package storetest

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// WriteFile creates the database file at path and runs each statement on it. It closes the file before it
// returns, so a caller can remove the file at once; a failed statement closes it too.
func WriteFile(t *testing.T, path string, statements []string) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(errors.Join(err, db.Close()))
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}
