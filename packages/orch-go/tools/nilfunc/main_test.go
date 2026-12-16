package nilfunc_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/tools/baseline"
	"github.com/BryanCE/orch/packages/orch-go/tools/nilfunc"
)

// source passes nil for a function parameter once, and for a slice parameter, which the rule allows.
const source = `package app

func run(work func(), names []string) {
	if work != nil {
		work()
	}
}

func Start() { run(nil, nil) }
`

const finding = "internal/app/app.go -> run(work)"

// module writes a module with one command and one package under a temp directory and returns its root.
func module(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{"go.mod": "module example.test/app\n\ngo 1.26\n", "internal/app/app.go": source, "cmd/app/main.go": "package main\n\nfunc main() {}\n"}
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func run(t *testing.T, root string, prune bool) (int, string) {
	t.Helper()
	var out bytes.Buffer
	return nilfunc.CheckRoot(root, "nilfunc-baseline.json", prune, &out), out.String()
}

func TestACallWithNilForAFunctionFails(t *testing.T) {
	code, out := run(t, module(t), false)
	if code != 1 || !strings.Contains(out, "check:nilfunc FAIL "+finding+": nil for a function value") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if strings.Contains(out, "names") {
		t.Fatalf("nil for a slice parameter was reported: %s", out)
	}
}

func TestABaselineCallPasses(t *testing.T) {
	root := module(t)
	if err := baseline.Write(filepath.Join(root, "nilfunc-baseline.json"), []string{finding}); err != nil {
		t.Fatal(err)
	}
	if code, out := run(t, root, false); code != 0 || out != "check:nilfunc ok: 1 baseline calls left\n" {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestABaselineCallGoneFromTheCodeFailsUntilPruned(t *testing.T) {
	root := module(t)
	gone := "internal/app/gone.go -> run(work)"
	path := filepath.Join(root, "nilfunc-baseline.json")
	if err := baseline.Write(path, []string{finding, gone}); err != nil {
		t.Fatal(err)
	}
	if code, out := run(t, root, false); code != 1 || !strings.Contains(out, gone+": gone from the code") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if code, out := run(t, root, true); code != 0 {
		t.Fatalf("exit %d after prune: %s", code, out)
	}
	held, err := baseline.Read(path, "")
	if err != nil || len(held) != 1 || held[0] != finding {
		t.Fatalf("baseline after prune: %v %v", held, err)
	}
}
