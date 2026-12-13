package apigen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSettingsSchema(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings-schema.json")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSettingsFilesKeepTheSchemasKeyOrder(t *testing.T) {
	path := writeSettingsSchema(t, "{\n  \"install\": {\"type\": \"object\", \"properties\": {\"z\": {}, \"a\": {}}},\n  \"project\": {\"type\": \"object\"}\n}\n")
	files, err := SettingsFiles(path)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"install":{"type":"object","properties":{"z":{},"a":{}}},"project":{"type":"object"}}` + "\n"
	if got := string(files["schema.gen.json"]); got != want {
		t.Fatalf("schemas:\n got %s\nwant %s", got, want)
	}
	if !strings.Contains(string(files["schema.gen.go"]), "//go:embed schema.gen.json") {
		t.Fatal("the Go file does not embed the schemas")
	}
}

func TestSettingsFilesRejectAMissingSchema(t *testing.T) {
	path := writeSettingsSchema(t, `{"install": {"type": "object"}}`)
	if _, err := SettingsFiles(path); err == nil || !strings.Contains(err.Error(), "no project schema") {
		t.Fatalf("error: %v", err)
	}
}
