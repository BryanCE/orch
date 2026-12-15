package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestATouchedPackageIsTestedWithEachPackageThatImportsIt(t *testing.T) {
	packages := []goPackage{
		{ImportPath: "m/store", Dir: "/m/store"},
		{ImportPath: "m/queue", Dir: "/m/queue", Imports: []string{"m/store", "fmt"}},
		{ImportPath: "m/cli", Dir: "/m/cli", Imports: []string{"m/queue"}},
		{ImportPath: "m/wire", Dir: "/m/wire", XTestImports: []string{"m/store"}},
		{ImportPath: "m/text", Dir: "/m/text"},
	}
	if tested := packagesToTest(packages, []string{"/m/store"}); !slices.Equal(tested, []string{"m/queue", "m/store", "m/wire"}) {
		t.Fatalf("tested %v", tested)
	}
	if tested := packagesToTest(packages, []string{"/m/gone"}); len(tested) != 0 {
		t.Fatalf("a directory with no package tests nothing: %v", tested)
	}
}

func TestTheFirstFailedCheckPrintsAllOfItsOutputAndAPassedCheckItsSummaryLines(t *testing.T) {
	var out bytes.Buffer
	failed, err := report(&out, outcome{check: check{name: "habits"}, printed: "table\ncheck:habits ok: any 2", elapsed: time.Second}, true)
	if err != nil || failed {
		t.Fatalf("a passed check reports as failed: %v", err)
	}
	failed, err = report(&out, outcome{check: check{name: "vet"}, printed: "a.go:1: bad\nb.go:2: bad", failed: true}, true)
	if err != nil || !failed {
		t.Fatalf("a failed check reports as passed: %v", err)
	}
	printed := out.String()
	if strings.Contains(printed, "table") || !strings.Contains(printed, "habits ok: any 2") || !strings.Contains(printed, "a.go:1: bad\nb.go:2: bad") {
		t.Fatalf("printed %q", printed)
	}
}

func TestALaterFailedCheckPrintsOneLineWithTheCommandThatShowsIt(t *testing.T) {
	var out bytes.Buffer
	later := outcome{check: check{name: "lint", argv: []string{"go", "run", "./tools/lint"}}, printed: "a.go:1: bad\nb.go:2: bad", failed: true}
	failed, err := report(&out, later, false)
	if err != nil || !failed {
		t.Fatalf("a failed check reports as passed: %v", err)
	}
	printed := out.String()
	if strings.Contains(printed, "a.go:1: bad") || !strings.Contains(printed, "later: 2 lines, shown by `go run ./tools/lint`") || strings.Count(printed, "\n") != 1 {
		t.Fatalf("printed %q", printed)
	}
}
