// Package gate is what a type-based check tool shares: loading the module's packages with type
// information, and reporting findings against a baseline that only shrinks.
package gate

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/baseline"
)

const loadMode = packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps

// Load loads the packages the patterns name, in the module at root, with syntax and type information. It
// fails on the first package that does not type-check, because a check over broken types is wrong.
func Load(root string, patterns ...string) ([]*packages.Package, error) {
	loaded, err := packages.Load(&packages.Config{Mode: loadMode, Dir: root}, patterns...)
	if err != nil {
		return nil, err
	}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("%s does not type-check: %v", pkg.PkgPath, pkg.Errors[0])
		}
	}
	return loaded, nil
}

// File is the path of file relative to the module root, with forward slashes.
func File(root string, filename string) (string, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	name, err := filepath.Rel(absolute, filename)
	return filepath.ToSlash(name), err
}

// Finding is one thing a check found: the baseline line that holds it, and the text that reports it.
type Finding struct {
	Key     string
	Message string
}

// Report is the outcome of one check against its baseline file.
type Report struct {
	Tool     string
	Path     string
	Shape    string
	Found    []Finding
	Summary  string
	PruneCmd string
}

// Run writes the findings the baseline does not hold, and the baseline lines whose finding is gone, to
// out. When prune is set it first deletes the gone lines. It returns the exit code.
func Run(out io.Writer, report Report, prune bool) int {
	keys := make([]string, len(report.Found))
	for i, finding := range report.Found {
		keys[i] = finding.Key
	}
	held, err := baseline.Read(report.Path, report.Shape)
	if err != nil {
		fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
		return 1
	}
	added, stale := baseline.Ratchet(keys, held)
	if prune && len(stale) > 0 {
		kept := slices.DeleteFunc(slices.Clone(held), func(line string) bool { return slices.Contains(stale, line) })
		if err := baseline.Write(report.Path, kept); err != nil {
			fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
			return 1
		}
		fmt.Fprintf(out, "check:%s pruned %d lines gone from the code\n", report.Tool, len(stale))
		stale = nil
	}
	for _, finding := range report.Found {
		if slices.Contains(added, finding.Key) {
			fmt.Fprintf(out, "check:%s FAIL %s\n", report.Tool, finding.Message)
		}
	}
	for _, line := range stale {
		fmt.Fprintf(out, "check:%s FAIL %s: gone from the code; run %s\n", report.Tool, line, report.PruneCmd)
	}
	if len(added) > 0 || len(stale) > 0 {
		fmt.Fprintf(out, "check:%s FAIL %d new findings, %d stale baseline lines\n", report.Tool, len(added), len(stale))
		return 1
	}
	fmt.Fprintf(out, "check:%s ok: %s\n", report.Tool, report.Summary)
	return 0
}
