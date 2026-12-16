package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAppendSystemParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/settings/append-system.ts") {
		switch call.Fn {
		case "PromptEntry":
			parity.Same(t, call, settings.PromptEntryFromText(parity.Arg[string](t, call, 0)))
		case "PromptPath":
			parity.Same(t, call, settings.PromptPathFrom(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), os.Getenv))
		default:
			t.Fatalf("unknown parity function %s", call.Fn)
		}
	}
}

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
