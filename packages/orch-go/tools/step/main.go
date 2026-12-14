// Command step runs the checks one Go edit passes before the next edit starts: the type check, then each
// ratchet at the same time, then the tests of the packages the edit touched and of their importers.
package main

import (
	"bytes"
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
	{"exported", []string{"go", "run", "./tools/exported"}},
	{"habits", []string{"go", "run", "./tools/habits"}},
	{"layers", []string{"go", "run", "./tools/layers"}},
	{"nilfunc", []string{"go", "run", "./tools/nilfunc"}},
	{"parity", []string{"bun", "../orch/scripts/check-parity.ts"}},
	{"parity-cases", []string{"bun", "../orch/scripts/parity-cases.ts"}},
	{"seams", []string{"go", "run", "./tools/seams"}},
	{"sumswitch", []string{"go", "run", "./tools/sumswitch"}},
	{"timers", []string{"bun", "../orch/scripts/check-timers.ts"}},
	{"unitctx", []string{"go", "run", "./tools/unitctx"}},
}

// outcome is what one check printed, its exit state and how long it ran.
type outcome struct {
	check   check
	printed string
	failed  bool
	elapsed time.Duration
}

func main() {
	full := flag.Bool("full", false, "test every package, not only the touched packages and their importers")
	flag.Parse()
	os.Exit(run(".", *full, os.Stdout))
}

// run runs the gate on the module at root and returns the exit code. A tree that does not type-check
// stops the gate: no later check reads it right.
func run(root string, full bool, out io.Writer) int {
	started := time.Now()
	if report(out, execute(root, typeCheck)) {
		return 1
	}
	failed := false
	for _, each := range executeAll(root, ratchets) {
		failed = report(out, each) || failed
	}
	tests, err := testCheck(root, full)
	if err != nil {
		fmt.Fprintf(out, "step FAIL %v\n", err)
		return 1
	}
	if len(tests.argv) == 0 {
		fmt.Fprintln(out, "step: ok    test          no Go package changed")
	} else {
		failed = report(out, execute(root, tests)) || failed
	}
	if failed {
		fmt.Fprintf(out, "step FAIL in %s\n", time.Since(started).Round(time.Second))
		return 1
	}
	fmt.Fprintf(out, "step ok in %s\n", time.Since(started).Round(time.Second))
	return 0
}

func execute(root string, each check) outcome {
	started := time.Now()
	command := exec.Command(each.argv[0], each.argv[1:]...)
	command.Dir = root
	printed, err := command.CombinedOutput()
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

// report writes one line for a check that passed, and everything a failed check printed. It returns
// whether the check failed.
func report(out io.Writer, done outcome) bool {
	seconds := done.elapsed.Round(100 * time.Millisecond)
	if done.failed {
		fmt.Fprintf(out, "step: FAIL  %-13s %s\n%s\n", done.check.name, seconds, done.printed)
		return true
	}
	last := done.printed[strings.LastIndex(done.printed, "\n")+1:]
	fmt.Fprintf(out, "step: ok    %-13s %-6s %s\n", done.check.name, seconds, last)
	return false
}

// testCheck is the test run of the gate: every package when full is set, else the touched packages and
// the packages that import them. It has no argv when nothing is to test.
func testCheck(root string, full bool) (check, error) {
	if full {
		return check{"test", []string{"go", "test", "./..."}}, nil
	}
	touched, err := touchedDirs(root)
	if err != nil || len(touched) == 0 {
		return check{name: "test"}, err
	}
	packages, err := listPackages(root)
	if err != nil {
		return check{}, err
	}
	tested := packagesToTest(packages, touched)
	if len(tested) == 0 {
		return check{name: "test"}, nil
	}
	return check{"test", append([]string{"go", "test"}, tested...)}, nil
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

// goPackage is one package of the module: its import path, its directory, and each import of its code
// and of its tests.
type goPackage struct {
	path    string
	dir     string
	imports []string
}

func listPackages(root string) ([]goPackage, error) {
	command := exec.Command("go", "list", "-f", `{{.ImportPath}}|{{.Dir}}|{{join .Imports ","}},{{join .TestImports ","}},{{join .XTestImports ","}}`, "./...")
	command.Dir = root
	listed, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	packages := []goPackage{}
	for line := range strings.Lines(string(listed)) {
		fields := strings.SplitN(strings.TrimSpace(line), "|", 3)
		if len(fields) == 3 {
			packages = append(packages, goPackage{path: fields[0], dir: fields[1], imports: strings.Split(fields[2], ",")})
		}
	}
	return packages, nil
}

// packagesToTest is the import path of each package in a touched directory, and of each package that
// imports one, sorted.
func packagesToTest(packages []goPackage, touched []string) []string {
	changed := []string{}
	for _, each := range packages {
		if slices.Contains(touched, each.dir) {
			changed = append(changed, each.path)
		}
	}
	tested := slices.Clone(changed)
	for _, each := range packages {
		if slices.ContainsFunc(each.imports, func(imported string) bool { return slices.Contains(changed, imported) }) {
			tested = append(tested, each.path)
		}
	}
	slices.Sort(tested)
	return slices.Compact(tested)
}
