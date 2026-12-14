package main

import (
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
	slices.SortFunc(counted, func(a, b gate.Tally) int { return strings.Compare(a.Key, b.Key) })
	want := []gate.Tally{{Key: "cmd/orch errcheck", Count: 1}, {Key: "internal/store errcheck", Count: 2}, {Key: "internal/store unused", Count: 1}}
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
