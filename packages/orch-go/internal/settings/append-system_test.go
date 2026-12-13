package settings

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAppendSystemParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/append-system.ts") {
		switch call.Fn {
		case "PromptEntry":
			parity.Same(t, call, PromptEntryFromText(parity.Arg[string](t, call, 0)))
		case "PromptPath":
			parity.Same(t, call, PromptPathFrom(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), func(key string) string {
				if key == "HOME" {
					return "/home/parity"
				}
				return ""
			}))
		default:
			t.Fatalf("unknown parity function %s", call.Fn)
		}
	}
}

func TestPromptEntriesReadWriteAndDefaultRemoval(t *testing.T) {
	root := t.TempDir()
	file := DefaultPromptFile{Path: PromptPath(filepath.Join(root, "APPEND_SYSTEM.md"))}
	written, err := writePromptEntries(file, []PromptEntry{"first", "second\nline"})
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
	read, err := readPromptEntries(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 2 || read[1] != "second\nline" {
		t.Fatalf("read entries: %#v", read)
	}
	if _, err := writePromptEntries(file, []PromptEntry{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(string(file.Path)); !os.IsNotExist(err) {
		t.Fatalf("default file still exists: %v", err)
	}
}
