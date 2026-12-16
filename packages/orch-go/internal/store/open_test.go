package store_test

import (
	"database/sql"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func writeStore(t *testing.T, statements ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "orch.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(t.Context(), statement); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenReadOnlyReadsStore(t *testing.T) {
	path := writeStore(t, "CREATE TABLE item (name TEXT NOT NULL)", "INSERT INTO item (name) VALUES ('a')")
	s, err := store.OpenReadOnly(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	var name string
	if err := s.DB().QueryRow(t.Context(), store.Stmt("SELECT name FROM item"))(&name); err != nil {
		t.Fatal(err)
	}
	if name != "a" {
		t.Fatalf("got %q, want %q", name, "a")
	}
}

func TestOpenReadOnlyRejectsWrites(t *testing.T) {
	path := writeStore(t, "CREATE TABLE item (name TEXT NOT NULL)", "INSERT INTO item (name) VALUES ('a')")
	s, err := store.OpenReadOnly(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	if _, err := s.DB().Exec(t.Context(), store.Stmt("INSERT INTO item (name) VALUES ('b')")); err == nil {
		t.Fatal("write unexpectedly succeeded")
	}
}

func TestOpenReadOnlyDoesNotCreateMissingStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	_, err := store.OpenReadOnly(t.Context(), path)
	if err == nil || !strings.Contains(err.Error(), "open store") {
		t.Fatalf("got error %v, want error containing %q", err, "open store")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("stat error = %v, want file to remain absent", err)
	}
}

func TestStoreConcurrentReads(t *testing.T) {
	path := writeStore(t, "CREATE TABLE item (name TEXT NOT NULL)", "INSERT INTO item (name) VALUES ('a')")
	s, err := store.OpenReadOnly(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var name string
			if err := s.DB().QueryRow(t.Context(), store.Stmt("SELECT name FROM item"))(&name); err != nil {
				errs <- err
				return
			}
			if name != "a" {
				errs <- fmt.Errorf("got %q, want %q", name, "a")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestTheStoreAddressOfAnAbsolutePathHasNoHost(t *testing.T) {
	address, err := store.StoreAddress(filepath.Join(t.TempDir(), "orch.db"), store.ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(address, "file:///") || strings.Contains(address, "%5C") || !strings.HasSuffix(address, "/orch.db?mode=ro") {
		t.Fatalf("address %q", address)
	}
}
