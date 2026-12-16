package commands_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
)

func TestContextReferenceFor(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "prompt.txt")
	if err := os.WriteFile(file, []byte("task"), 0o600); err != nil {
		t.Fatal(err)
	}
	gotFile, err := commands.ContextReference(file)
	if err != nil {
		t.Fatal(err)
	}
	if gotFile.Path != file || gotFile.Kind != "file" {
		t.Fatalf("file reference = %#v", gotFile)
	}
	gotDir, err := commands.ContextReference(dir)
	if err != nil {
		t.Fatal(err)
	}
	if gotDir.Kind != "directory" {
		t.Fatalf("directory reference = %#v", gotDir)
	}
}

func TestReadPromptFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "prompt.txt")
	if err := os.WriteFile(file, []byte("  task text\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := commands.ReadPromptFile(file)
	if err != nil || got != "task text" {
		t.Fatalf("ReadPromptFile = %q, %v", got, err)
	}
	if err := os.WriteFile(file, []byte(" \n\t"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = commands.ReadPromptFile(file)
	if err == nil || !strings.Contains(err.Error(), "prompt.txt is empty; a task needs a prompt.") {
		t.Fatalf("empty prompt error = %v", err)
	}
}
