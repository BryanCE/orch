// Command lint runs the ready-made linters of .golangci.yml and holds each linter's count in each package
// to lint-baseline.json, which only goes down.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
)

// linter is the program that runs the ready-made linters, at the one version the config is written for.
const linter = "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0"

// issue is one finding, as the linter program reports it.
type issue struct {
	FromLinter string
	Pos        struct{ Filename string }
}

// report is what the linter program prints with its JSON output.
type report struct {
	Issues []issue
}

func main() {
	path := flag.String("baseline", "lint-baseline.json", "the count of each linter per package that predates the gate")
	prune := flag.Bool("prune", false, "lower the baseline to the current counts, or create it")
	flag.Parse()
	os.Exit(check(".", *path, *prune, os.Stdout))
}

// check lints the module at root, writes the report to out, and returns the exit code.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	issues, err := lint(root)
	if err != nil {
		fmt.Fprintf(out, "check:lint FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	return gate.RunCounts(out, gate.Counts{
		Tool:     "lint",
		Path:     baselinePath,
		Shape:    `"<dir> <linter> <count>"`,
		Found:    tallies(issues),
		Summary:  totals(issues),
		PruneCmd: "go run ./tools/lint -prune",
	}, prune)
}

// lint runs the linter program on the module at root, built with the Go version the module names, and
// returns each finding.
func lint(root string) ([]issue, error) {
	version, err := goVersion(root)
	if err != nil {
		return nil, err
	}
	var printed, failure bytes.Buffer
	command := exec.Command("go", "run", linter, "run", "--output.json.path", "stdout", "--output.text.path", os.DevNull, "./...")
	command.Dir = root
	command.Env = append(os.Environ(), "GOTOOLCHAIN="+version)
	command.Stdout, command.Stderr = &printed, &failure
	runErr := command.Run()
	var found report
	if err := json.NewDecoder(&printed).Decode(&found); err != nil {
		return nil, fmt.Errorf("the linter program printed no report: %w: %v: %s", err, runErr, bytes.TrimSpace(failure.Bytes()))
	}
	var exited *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exited) {
		return nil, runErr
	}
	return found.Issues, nil
}

// goVersion is the Go version the module at root builds with, as the toolchain names it.
func goVersion(root string) (string, error) {
	command := exec.Command("go", "env", "GOVERSION")
	command.Dir = root
	printed, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("go env GOVERSION: %w", err)
	}
	return strings.TrimSpace(string(printed)), nil
}

// tallies is the count of each linter's findings in each package directory, keyed "<dir> <linter>",
// with the linter as its guard.
func tallies(issues []issue) []gate.Counted {
	counts := map[string]int{}
	linters := map[string]gate.Linter{}
	for _, each := range issues {
		key := path.Dir(filepath.ToSlash(each.Pos.Filename)) + " " + each.FromLinter
		counts[key]++
		linters[key] = gate.Linter(each.FromLinter)
	}
	found := make([]gate.Counted, 0, len(counts))
	for key, count := range counts {
		found = append(found, gate.Counted{Tally: gate.Tally{Key: key, Count: count}, Guard: linters[key]})
	}
	return found
}

// totals is the module's count of each linter's findings, as "errcheck 303, unused 12".
func totals(issues []issue) string {
	counts := map[string]int{}
	for _, each := range issues {
		counts[each.FromLinter]++
	}
	parts := []string{}
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		parts = append(parts, name+" "+strconv.Itoa(counts[name]))
	}
	if len(parts) == 0 {
		return "no finding"
	}
	return strings.Join(parts, ", ")
}
