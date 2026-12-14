package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
)

func found(linter string, file string) issue {
	each := issue{FromLinter: linter}
	each.Pos.Filename = file
	return each
}

func TestFindingsAreCountedPerPackageAndLinter(t *testing.T) {
	issues := []issue{found("errcheck", "internal/store/a.go"), found("errcheck", "internal/store/b.go"), found("unused", "internal/store/a.go"), found("errcheck", "cmd/orch/main.go")}
	counted := tallies(issues)
	slices.SortFunc(counted, func(a, b gate.Counted) int { return strings.Compare(a.Key, b.Key) })
	want := []gate.Counted{
		{Tally: gate.Tally{Key: "cmd/orch errcheck", Count: 1}, Guard: gate.LinterErrcheck},
		{Tally: gate.Tally{Key: "internal/store errcheck", Count: 2}, Guard: gate.LinterErrcheck},
		{Tally: gate.Tally{Key: "internal/store unused", Count: 1}, Guard: gate.LinterUnused},
	}
	if !slices.Equal(counted, want) {
		t.Fatalf("counted %v", counted)
	}
	if summary := totals(issues); summary != "errcheck 3, unused 1" {
		t.Fatalf("totals %q", summary)
	}
	if summary := totals(nil); summary != "no finding" {
		t.Fatalf("totals of nothing %q", summary)
	}
}

// enabledLinters is each linter name under `enable:` in the config at path.
func enabledLinters(t *testing.T, path string) []string {
	t.Helper()
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, listed, found := strings.Cut(string(config), "  enable:\n")
	if !found {
		t.Fatalf("%s has no enable list", path)
	}
	names := []string{}
	for line := range strings.Lines(listed) {
		name, isEntry := strings.CutPrefix(strings.TrimSpace(line), "- ")
		if !isEntry {
			break
		}
		names = append(names, name)
	}
	return names
}

func TestEveryEnabledLinterHasItsPattern(t *testing.T) {
	names := enabledLinters(t, "../../.golangci.yml")
	if len(names) == 0 {
		t.Fatal("the config enables no linter")
	}
	for _, name := range names {
		if _, known := gate.Linter(name).Pattern(); !known {
			t.Errorf("linter %s is enabled in .golangci.yml and has no pattern in tools/gate/pattern.go", name)
		}
	}
}
