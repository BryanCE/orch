// Command check is the Go gate: the type check, then each ratchet at the same time, then the pairing
// checks and the tests of every package. With -changed it checks one edit: it skips the pairing checks
// and tests only the packages the edit touched and their importers.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/testenv"
)

// check is one command of the gate.
type check struct {
	name string
	argv []string
}

var typeCheck = check{"vet", []string{"go", "vet", "./..."}}

// ratchets are the checks that hold what earlier edits won. They read the tree and run at the same time.
var ratchets = []check{
	{"apigen", []string{"go", "run", "./cmd/apigen", "-check"}},
	{"dupes", []string{"go", "run", "./tools/dupes"}},
	{"habits", []string{"go", "run", "./tools/habits"}},
	{"layers", []string{"go", "run", "./tools/layers"}},
	{"lint", []string{"go", "run", "./tools/lint"}},
	{"seams", []string{"go", "run", "./tools/seams"}},
	{"timers", []string{"bun", "../orch/scripts/check-timers.ts"}},
	{"twins", []string{"go", "run", "./tools/twins"}},
	{"typed", []string{"go", "run", "./tools/typed"}},
}

// pairing are the checks that hold Go to TypeScript. They read what a Go edit does not change and take
// more than a minute each, so only the full gate runs them.
var pairing = []check{
	{"parity", []string{"bun", "../orch/scripts/check-parity.ts"}},
	{"parity-cases", []string{"bun", "../orch/scripts/parity-cases.ts"}},
}

// outcome is what one check printed, its exit state and how long it ran.
type outcome struct {
	check   check
	printed string
	failed  bool
	elapsed time.Duration
}

func main() {
	changed := flag.Bool("changed", false, "check one edit: skip the pairing checks, and test only the packages that changed and their importers")
	flag.Parse()
	os.Exit(run(".", !*changed, os.Stdout))
}

// run runs the gate on the module at root and returns the exit code. A tree that does not type-check
// stops the gate: no later check reads it right.
func run(root string, full bool, out io.Writer) int {
	started := time.Now()
	if report(out, execute(root, typeCheck)) {
		return 1
	}
	failed := false
	checks := ratchets
	if full {
		checks = slices.Concat(ratchets, pairing)
	}
	for _, each := range executeAll(root, checks) {
		failed = report(out, each) || failed
	}
	tested, err := packagesUnderTest(root, full)
	if err != nil {
		fmt.Fprintf(out, "gate FAIL %v\n", err)
		return 1
	}
	if len(tested) == 0 {
		fmt.Fprintln(out, "gate: ok    test          no Go package changed")
	} else {
		failed = report(out, execute(root, check{"test", append([]string{"go", "test"}, tested...)})) || failed
	}
	if failed {
		fmt.Fprintf(out, "gate FAIL in %s\n", time.Since(started).Round(time.Second))
		return 1
	}
	fmt.Fprintf(out, "gate ok in %s\n", time.Since(started).Round(time.Second))
	return 0
}

func execute(root string, each check) outcome {
	started := time.Now()
	command := exec.Command(each.argv[0], each.argv[1:]...)
	command.Dir = root
	command.Env = testenv.Isolated(os.Environ())
	printed, err := command.CombinedOutput()
	var exited *exec.ExitError
	if err != nil && !errors.As(err, &exited) {
		printed = fmt.Appendf(printed, "\n%s did not start: %v", each.argv[0], err)
	}
	return outcome{check: each, printed: string(bytes.TrimSpace(printed)), failed: err != nil, elapsed: time.Since(started)}
}

// executeAll runs the checks at the same time and returns their outcomes in the order of checks.
func executeAll(root string, checks []check) []outcome {
	outcomes := make([]outcome, len(checks))
	var running sync.WaitGroup
	for i, each := range checks {
		running.Go(func() { outcomes[i] = execute(root, each) })
	}
	running.Wait()
	return outcomes
}

// report writes one line for a check that passed, with each summary line it printed, and everything a
// failed check printed. It returns whether the check failed.
func report(out io.Writer, done outcome) bool {
	seconds := done.elapsed.Round(100 * time.Millisecond)
	if done.failed {
		fmt.Fprintf(out, "gate: FAIL  %-13s %s\n%s\n", done.check.name, seconds, done.printed)
		return true
	}
	fmt.Fprintf(out, "gate: ok    %-13s %s\n", done.check.name, seconds)
	for line := range strings.Lines(done.printed) {
		if summary, isSummary := strings.CutPrefix(strings.TrimSpace(line), "check:"); isSummary {
			fmt.Fprintf(out, "            %s\n", summary)
		}
	}
	return false
}

// packagesUnderTest is what the gate tests: every package when full is set, else the touched packages
// and the packages that import them.
func packagesUnderTest(root string, full bool) ([]string, error) {
	if full {
		return []string{"./..."}, nil
	}
	touched, err := touchedDirs(root)
	if err != nil || len(touched) == 0 {
		return nil, err
	}
	packages, err := listPackages(root)
	if err != nil {
		return nil, err
	}
	return packagesToTest(packages, touched), nil
}

// touchedDirs is each directory under root with a Go file that differs from the last commit or that git
// does not track yet, as an absolute path.
func touchedDirs(root string) ([]string, error) {
	dirs := []string{}
	for _, argv := range [][]string{{"git", "diff", "--name-only", "--relative", "HEAD"}, {"git", "ls-files", "--others", "--exclude-standard"}} {
		command := exec.Command(argv[0], argv[1:]...)
		command.Dir = root
		listed, err := command.Output()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", strings.Join(argv, " "), err)
		}
		for name := range strings.Lines(string(listed)) {
			if name = strings.TrimSpace(name); strings.HasSuffix(name, ".go") {
				dir, err := filepath.Abs(filepath.Join(root, filepath.Dir(name)))
				if err != nil {
					return nil, err
				}
				dirs = append(dirs, dir)
			}
		}
	}
	slices.Sort(dirs)
	return slices.Compact(dirs), nil
}

// goPackage is one package of the module, as `go list -json` states it.
type goPackage struct {
	ImportPath   string
	Dir          string
	Imports      []string
	TestImports  []string
	XTestImports []string
}

// imports reports whether the package's code or its tests import path.
func (p goPackage) imports(path string) bool {
	return slices.Contains(p.Imports, path) || slices.Contains(p.TestImports, path) || slices.Contains(p.XTestImports, path)
}

func listPackages(root string) ([]goPackage, error) {
	command := exec.Command("go", "list", "-json=ImportPath,Dir,Imports,TestImports,XTestImports", "./...")
	command.Dir = root
	listed, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	packages := []goPackage{}
	for decoder := json.NewDecoder(bytes.NewReader(listed)); decoder.More(); {
		var each goPackage
		if err := decoder.Decode(&each); err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		packages = append(packages, each)
	}
	return packages, nil
}

// packagesToTest is the import path of each package in a touched directory, and of each package that
// imports one, sorted.
func packagesToTest(packages []goPackage, touched []string) []string {
	changed := []string{}
	for _, each := range packages {
		if slices.Contains(touched, each.Dir) {
			changed = append(changed, each.ImportPath)
		}
	}
	tested := slices.Clone(changed)
	for _, each := range packages {
		if slices.ContainsFunc(changed, each.imports) {
			tested = append(tested, each.ImportPath)
		}
	}
	slices.Sort(tested)
	return slices.Compact(tested)
}
