package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeGoFile writes a Go file under root that imports the given packages.
func writeGoFile(t *testing.T, root, name string, imports ...string) {
	t.Helper()
	var body strings.Builder
	body.WriteString("package p\n\nimport (\n")
	for _, imported := range imports {
		body.WriteString("\t_ " + `"` + imported + `"` + "\n")
	}
	body.WriteString(")\n")
	full := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDatabaseImportOutsideTheStoreFails(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, map[string][]string{"internal/identity/self.go": nil})
	seedBaseline(t, root, nil)
	writeGoFile(t, root, "internal/queue/queue.go", "database/sql")
	writeGoFile(t, root, "internal/queue/queue_test.go", "modernc.org/sqlite")
	code, out := run(root, options{})
	if code != 1 {
		t.Fatalf("exit code %d, want 1; output:\n%s", code, out)
	}
	for _, want := range []string{"internal/queue/queue.go imports database/sql", "internal/queue/queue_test.go imports modernc.org/sqlite"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q; output:\n%s", want, out)
		}
	}
}

func TestDatabaseImportInsideTheStorePasses(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, map[string][]string{"internal/identity/self.go": nil})
	seedBaseline(t, root, nil)
	writeGoFile(t, root, "internal/store/open.go", "database/sql", "modernc.org/sqlite")
	writeGoFile(t, root, "internal/store/storetest/fixture.go", "database/sql")
	if code, out := run(root, options{}); code != 0 {
		t.Fatalf("exit code %d, want 0; output:\n%s", code, out)
	}
}
