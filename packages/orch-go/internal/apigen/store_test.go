package apigen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeStoreSchema(t *testing.T, schema string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "store-schema.json")
	if err := os.WriteFile(path, []byte(schema), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStoreFilesGeneratesRowsAndScanners(t *testing.T) {
	path := writeStoreSchema(t, `{"tables":[{"name":"outbox","columns":[{"name":"id","type":"text","notNull":true},{"name":"attempts","type":"integer","notNull":true},{"name":"note","type":"text","notNull":false},{"name":"cost","type":"real","notNull":false}]}]}`)
	files, err := StoreFiles(path)
	if err != nil {
		t.Fatal(err)
	}
	source := string(files["schema.gen.go"])
	for _, line := range []string{
		"type OutboxRow struct {",
		"Note     *string",
		"Cost     *float64",
		`OutboxColumns = "id, attempts, note, cost"`,
		"err := scan(&row.ID, &row.Attempts, &row.Note, &row.Cost)",
	} {
		if !strings.Contains(source, line) {
			t.Errorf("generated source does not contain %q:\n%s", line, source)
		}
	}
}

func TestStoreFilesPreservesTableOrder(t *testing.T) {
	path := writeStoreSchema(t, `{"tables":[{"name":"b_table","columns":[]},{"name":"a_table","columns":[]}]}`)
	files, err := StoreFiles(path)
	if err != nil {
		t.Fatal(err)
	}
	source := string(files["schema.gen.go"])
	if strings.Index(source, "type BTableRow") > strings.Index(source, "type ATableRow") {
		t.Fatalf("generated source does not preserve table order:\n%s", source)
	}
}

func TestStoreFilesRejectsUnknownSQLiteType(t *testing.T) {
	path := writeStoreSchema(t, `{"tables":[{"name":"items","columns":[{"name":"data","type":"blob","notNull":true}]}]}`)
	_, err := StoreFiles(path)
	if err == nil || !strings.Contains(err.Error(), "which apigen does not know") {
		t.Fatalf("StoreFiles error = %v, want unknown SQLite type", err)
	}
}

func TestStoreFilesRejectsNoTables(t *testing.T) {
	path := writeStoreSchema(t, `{"tables": []}`)
	_, err := StoreFiles(path)
	if err == nil || !strings.Contains(err.Error(), "lists no tables") {
		t.Fatalf("StoreFiles error = %v, want no tables", err)
	}
}
