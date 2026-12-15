// Command check is the Go gate: the type check, then, at the same time, each ratchet, the parity cases
// and the tests of every package. With -changed it checks one edit: it skips the parity cases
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
// Their order is the order of the work: the gate shows the findings of the first one that fails.
var ratchets = []check{
	{"apigen", []string{"go", "run", "./cmd/apigen", "-check"}},
	{"parity", []string{"bun", "../orch/scripts/check-parity.ts"}},
	{"layers", []string{"go", "run", "./tools/layers"}},
	{"twins", []string{"go", "run", "./tools/twins"}},
	{"habits", []string{"go", "run", "./tools/habits"}},
	{"typed", []string{"go", "run", "./tools/typed"}},
	{"lint", []string{"go", "run", "./tools/lint"}},
	{"dupes", []string{"go", "run", "./tools/dupes"}},
	{"seams", []string{"go", "run", "./tools/seams"}},
	{"timers", []string{"bun", "../orch/scripts/check-timers.ts"}},
}

// pairing is the check that holds the committed parity cases to what TypeScript prints. It runs every
// parity script, which takes about ten seconds and reads nothing a Go edit changes, so only the full
// gate runs it.
var pairing = []check{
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
	changed := flag.Bool("changed", false, "check one edit: skip the parity cases, and test only the packages that changed and their importers")
	flag.Parse()
	os.Exit(run(".", !*changed, os.Stdout))
}

// run runs the gate on the module at root and returns the exit code. A tree that does not type-check
// stops the gate: no later check reads it right. The gate shows one piece of work: the findings of the
// first check that fails, in the order tests, ratchets, parity cases. Each later failed check gets one line.
func run(root string, full bool, out io.Writer) int {
	started := time.Now()
	failed, err := reportTypeCheck(out, execute(root, typeCheck))
	if err != nil || failed {
		return 1
	}
	tested, err := gatePackages(root, full, out)
	if err != nil {
		return 1
	}
	checks := checksFor(tested, full)
	work, err := reportChecks(root, checks, out)
	if err != nil {
		return 1
	}
	return finishRun(out, work, time.Since(started).Round(time.Second))
}

func reportTypeCheck(out io.Writer, done outcome) (bool, error) {
	failed, err := report(out, done, true)
	if err != nil || !failed {
		return failed, err
	}
	_, err = fmt.Fprintln(out, "check NEXT: make the module compile. Fix the errors above, then run the check again. Nothing else is work.")
	return true, err
}

func gatePackages(root string, full bool, out io.Writer) ([]string, error) {
	tested, err := packagesUnderTest(root, full)
	if err != nil {
		if _, writeErr := fmt.Fprintf(out, "check FAIL %v\n", err); writeErr != nil {
			return nil, writeErr
		}
		return nil, err
	}
	if len(tested) == 0 {
		if _, err := fmt.Fprintln(out, "check: ok    test          no Go package changed"); err != nil {
			return nil, err
		}
	}
	return tested, nil
}

func checksFor(tested []string, full bool) []check {
	checks := []check{}
	if len(tested) > 0 {
		checks = append(checks, check{"test", append([]string{"go", "test"}, tested...)})
	}
	checks = append(checks, ratchets...)
	if full {
		checks = append(checks, pairing...)
	}
	return checks
}

func reportChecks(root string, checks []check, out io.Writer) ([]string, error) {
	work := []string{}
	for _, each := range executeAll(root, checks) {
		failed, err := report(out, each, len(work) == 0)
		if err != nil {
			return nil, err
		}
		if failed {
			work = append(work, each.check.name)
		}
	}
	return work, nil
}

func finishRun(out io.Writer, work []string, elapsed time.Duration) int {
	if len(work) == 0 {
		if _, err := fmt.Fprintf(out, "check ok in %s\n", elapsed); err != nil {
			return 1
		}
		return 0
	}
	if _, err := fmt.Fprintf(out, "check NEXT: fix %s, with its findings above, then run the check again. %d more checks fail, and each waits for its turn.\n", work[0], len(work)-1); err != nil {
		return 1
	}
	if _, err := fmt.Fprintf(out, "check FAIL in %s\n", elapsed); err != nil {
		return 1
	}
	return 1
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

// report writes one line for a check that passed, with each summary line it printed. For a failed check
// it writes everything the check printed when shown is set, else one line with the command that shows
// it. It returns whether the check failed.
func report(out io.Writer, done outcome, shown bool) (bool, error) {
	seconds := done.elapsed.Round(100 * time.Millisecond)
	if done.failed && shown {
		_, err := fmt.Fprintf(out, "check: FAIL  %-13s %s\n%s\n", done.check.name, seconds, done.printed)
		return true, err
	}
	if done.failed {
		_, err := fmt.Fprintf(out, "check: FAIL  %-13s %s  later: %d lines, shown by `%s`\n", done.check.name, seconds, strings.Count(done.printed, "\n")+1, strings.Join(done.check.argv, " "))
		return true, err
	}
	if _, err := fmt.Fprintf(out, "check: ok    %-13s %s\n", done.check.name, seconds); err != nil {
		return false, err
	}
	for line := range strings.Lines(done.printed) {
		if summary, isSummary := strings.CutPrefix(strings.TrimSpace(line), "check:"); isSummary {
			if _, err := fmt.Fprintf(out, "            %s\n", summary); err != nil {
				return false, err
			}
		}
	}
	return false, nil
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
