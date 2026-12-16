package exported_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/tools/exported"
)

const fieldsSource = `package lib

import "encoding/json"

type counter struct{ Count int }

type wire struct{ Name string }

func Tally() int {
	held := counter{Count: 1}
	return held.Count
}

func Encode() ([]byte, error) { return json.Marshal(wire{Name: "a"}) }
`

// TestFieldOfAnInternalStructIsUnexported runs the rename on a copy of the fixture: a field no reflection
// can read takes its unexported form, and a field of a struct that goes to json.Marshal keeps its name.
func TestFieldOfAnInternalStructIsUnexported(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "internal", "lib", "fields.go")
	if err := os.WriteFile(file, []byte(fieldsSource), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := exported.UnexportRoot(root, &out); code != 0 {
		t.Fatalf("exit %d:\n%s", code, out.String())
	}
	renamed, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	text := string(renamed)
	if !strings.Contains(text, "counter{count: 1}") || !strings.Contains(text, "held.count") {
		t.Errorf("the internal field kept its name:\n%s\n%s", text, out.String())
	}
	if !strings.Contains(text, "wire{Name: ") {
		t.Errorf("the field json reads lost its name:\n%s\n%s", text, out.String())
	}
}
