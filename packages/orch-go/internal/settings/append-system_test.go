package settings_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func TestPromptEntriesReadWriteAndDefaultRemoval(t *testing.T) {
	root := t.TempDir()
	file := settings.DefaultPromptFile{Path: settings.PromptPath(filepath.Join(root, "APPEND_SYSTEM.md"))}
	written, err := settings.WritePromptEntries(file, []settings.PromptEntry{"first", "second\nline"})
	if err != nil {
		t.Fatal(err)
	}
	if len(written.Entries) != 2 {
		t.Fatalf("entries: %#v", written.Entries)
	}
	data, err := os.ReadFile(string(file.Path))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "first\n\nsecond\nline\n" {
		t.Fatalf("file contents %q", data)
	}
	read, err := settings.ReadPromptEntries(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 2 || read[1] != "second\nline" {
		t.Fatalf("read entries: %#v", read)
	}
	if _, err := settings.WritePromptEntries(file, []settings.PromptEntry{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(string(file.Path)); !os.IsNotExist(err) {
		t.Fatalf("default file still exists: %v", err)
	}
}
