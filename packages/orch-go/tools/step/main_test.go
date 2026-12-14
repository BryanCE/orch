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
		{path: "m/store", dir: "/m/store"},
		{path: "m/queue", dir: "/m/queue", imports: []string{"m/store", "fmt"}},
		{path: "m/cli", dir: "/m/cli", imports: []string{"m/queue"}},
		{path: "m/text", dir: "/m/text"},
	}
	if tested := packagesToTest(packages, []string{"/m/store"}); !slices.Equal(tested, []string{"m/queue", "m/store"}) {
		t.Fatalf("tested %v", tested)
	}
	if tested := packagesToTest(packages, []string{"/m/gone"}); len(tested) != 0 {
		t.Fatalf("a directory with no package tests nothing: %v", tested)
	}
}

func TestAFailedCheckPrintsAllOfItsOutputAndAPassedCheckItsLastLine(t *testing.T) {
	var out bytes.Buffer
	if report(&out, outcome{check: check{name: "habits"}, printed: "table\ncheck:habits ok: any 2", elapsed: time.Second}) {
		t.Fatal("a passed check reports as failed")
	}
	if !report(&out, outcome{check: check{name: "vet"}, printed: "a.go:1: bad\nb.go:2: bad", failed: true}) {
		t.Fatal("a failed check reports as passed")
	}
	printed := out.String()
	if strings.Contains(printed, "table") || !strings.Contains(printed, "check:habits ok: any 2") || !strings.Contains(printed, "a.go:1: bad\nb.go:2: bad") {
		t.Fatalf("printed %q", printed)
	}
}
