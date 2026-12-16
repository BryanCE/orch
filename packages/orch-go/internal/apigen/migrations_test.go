package apigen_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/apigen"
)

func TestMigrationFilesGeneratesDrizzleMigrations(t *testing.T) {
	folder := t.TempDir()
	migrationA := []byte("one;\n--> statement-breakpoint\ntwo;")
	writeMigration(t, folder, "20250102030405_a", migrationA)
	writeMigration(t, folder, "20260102030405_b", []byte("three;"))
	if err := os.Mkdir(filepath.Join(folder, "zzz"), 0o755); err != nil {
		t.Fatal(err)
	}

	files, err := apigen.MigrationFiles(folder)
	if err != nil {
		t.Fatal(err)
	}
	source := string(files["migrations.gen.go"])
	if strings.Count(source, "{Name:") != 2 {
		t.Fatalf("generated migration count = %d, want 2:\n%s", strings.Count(source, "{Name:"), source)
	}
	if strings.Index(source, "20250102030405_a") > strings.Index(source, "20260102030405_b") {
		t.Fatalf("migrations are not sorted by folder name:\n%s", source)
	}
	wantMillis := time.Date(2025, time.January, 2, 3, 4, 5, 0, time.UTC).UnixMilli()
	if !strings.Contains(source, fmt.Sprintf("FolderMillis: %d", wantMillis)) {
		t.Errorf("generated source does not contain folder timestamp %d:\n%s", wantMillis, source)
	}
	digest := sha256.Sum256(migrationA)
	if !strings.Contains(source, fmt.Sprintf("Hash: %q", fmt.Sprintf("%x", digest))) {
		t.Errorf("generated source does not contain SHA-256 %x:\n%s", digest, source)
	}
	if !strings.Contains(source, `Statements: []string{"one;\n", "\ntwo;"}`) {
		t.Errorf("generated source does not preserve split statement text:\n%s", source)
	}
}

func writeMigration(t *testing.T, folder, name string, contents []byte) {
	t.Helper()
	path := filepath.Join(folder, name, "migration.sql")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
}
