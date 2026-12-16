package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const source = `package sample

type Deps struct{ Name *string; Count, Limit *int64; Open bool }

type ReadDeps struct{ Read func() (any, error) }

func Pick[T any](rows map[string]interface{}) T {
	defer func() { _ = recover() }()
	picked, ok := rows["a"].(T)
	if !ok {
		panic("no row")
	}
	switch rows["b"].(type) {
	}
	return shape.Reshape[T](picked)
}

func Find(store Store, agentId string, hostID *string, name string) Row { return store.Find(agentId, hostID, name) }

func (d Deps) Find(agentId AgentId) Row { return find(agentId) }

func shellWords() map[string]bool { return map[string]bool{"if": true} }

func NewDeps() *Deps { return &Deps{} } //nolint:ireturn // a nolint comment is counted

// nolinting in a sentence is no directive.

func Has(names []string, name string) bool {
	for _, each := range names {
		if each == name {
			return true
		}
	}
	return false
}
`

func writeModule(t *testing.T, text string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "internal", "sample")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"sample.go": text, "sample_test.go": source, "sample.gen.go": source} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func run(t *testing.T, root string, prune bool) (int, string) {
	t.Helper()
	var out bytes.Buffer
	return check(root, "habits-baseline.json", prune, &out), out.String()
}

func TestEachHabitIsCountedInHandWrittenFilesOnly(t *testing.T) {
	root := writeModule(t, source)
	if code, out := run(t, root, true); code != 0 {
		t.Fatalf("the first prune writes the baseline: %d %s", code, out)
	}
	written, err := os.ReadFile(filepath.Join(root, "habits-baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"internal/sample any 2", "internal/sample assert 1", "internal/sample deps 2", "internal/sample discard 1", "internal/sample forwarder 1", "internal/sample getter 1", "internal/sample membership 1", "internal/sample nolint 1", "internal/sample panic 1", "internal/sample pointer-field 3", "internal/sample recover 1", "internal/sample reshape 1", "internal/sample string-id 2"} {
		if !strings.Contains(string(written), `"`+line+`"`) {
			t.Errorf("baseline lacks %q: %s", line, written)
		}
	}
	if code, out := run(t, root, false); code != 0 || !strings.Contains(out, "check:habits ok: any 2, assert 1, deps 2, discard 1, forwarder 1, getter 1, membership 1, nolint 1, panic 1, pointer-field 3, recover 1, reshape 1, string-id 2") {
		t.Fatalf("the written baseline passes: %d %s", code, out)
	}
}

func TestACountThatRisesFailsAndACountThatFallsAsksForThePrune(t *testing.T) {
	root := writeModule(t, source)
	run(t, root, true)
	path := filepath.Join(root, "internal", "sample", "sample.go")
	if err := os.WriteFile(path, []byte(source+"\nvar extra any\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := run(t, root, false); code != 1 || !strings.Contains(out, "check:habits FAIL internal/sample any 3: above the baseline") {
		t.Fatalf("a risen count fails: %d %s", code, out)
	}
	if code, out := run(t, root, true); code != 1 {
		t.Fatalf("a prune never raises the baseline: %d %s", code, out)
	}
	if err := os.WriteFile(path, []byte("package sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := run(t, root, false); code != 1 || !strings.Contains(out, "the count fell; run go run ./tools/habits -prune") {
		t.Fatalf("a fallen count asks for the prune: %d %s", code, out)
	}
	if code, out := run(t, root, true); code != 0 {
		t.Fatalf("the prune lowers the baseline: %d %s", code, out)
	}
	if code, out := run(t, root, false); code != 0 {
		t.Fatalf("the lowered baseline passes: %d %s", code, out)
	}
}

func TestEveryHabitHasItsPattern(t *testing.T) {
	for _, each := range habits {
		if _, known := each.name.Pattern(); !known {
			t.Errorf("habit %s has no pattern in tools/gate/pattern.go", each.name)
		}
	}
}
