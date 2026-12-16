// Command lint runs the ready-made linters of .golangci.yml and holds each linter's count in each package
// to lint-baseline.json, which only goes down.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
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
	landing := flag.String("land", "", "write the first baseline lines of this linter, in the change that enables it")
	flag.Parse()
	counts, err := counted(".", *path, packageDirs(flag.Args()))
	if err != nil {
		os.Exit(gate.Fail(os.Stdout, "lint", err))
	}
	if *landing != "" {
		os.Exit(gate.LandCounts(os.Stdout, counts, gate.Linter(*landing)))
	}
	os.Exit(gate.RunCounts(os.Stdout, counts, *prune))
}

// packageDirs is each package argument as the directory a baseline line names: "./internal/acp/" is
// "internal/acp".
func packageDirs(arguments []string) []string {
	dirs := make([]string, len(arguments))
	for i, argument := range arguments {
		dirs[i] = path.Clean(filepath.ToSlash(argument))
	}
	return dirs
}

// counted lints the package directories dirs of the module at root, or the whole module when dirs is
// empty, and counts each linter's findings against the baseline at baselinePath.
func counted(root string, baselinePath string, dirs []string) (gate.Counts, error) {
	issues, err := lint(root, dirs)
	if err != nil {
		return gate.Counts{}, err
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	return gate.Counts{
		Tool:     "lint",
		Path:     baselinePath,
		Shape:    `"<dir> <linter> <count>"`,
		Found:    tallies(issues),
		Summary:  totals(issues),
		PruneCmd: "go run ./tools/lint -prune",
		Scope:    dirs,
	}, nil
}

// lint runs the linter program on the package directories dirs of the module at root, or on the whole
// module when dirs is empty, built with the Go version the module names, and returns each finding.
func lint(root string, dirs []string) ([]issue, error) {
	version, err := goVersion(root)
	if err != nil {
		return nil, err
	}
	var printed, failure bytes.Buffer
	targets := []string{"./..."}
	if len(dirs) > 0 {
		targets = make([]string, len(dirs))
		for i, dir := range dirs {
			targets[i] = "./" + dir
		}
	}
	command := exec.Command("go", append([]string{"run", linter, "run", "--allow-parallel-runners", "--output.json.path", "stdout", "--output.text.path", os.DevNull}, targets...)...)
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
	if bytes.Contains(failure.Bytes(), []byte("typechecking error")) {
		return nil, fmt.Errorf("a package does not compile, so the linter skipped it and its count is not true: %s", bytes.TrimSpace(failure.Bytes()))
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
