// Package gate is what the check tools share: reporting findings, or counts, against a baseline that
// only shrinks.
package gate

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/tools/baseline"
)

// File is the path of file relative to the module root, with forward slashes.
func File(root string, filename string) (string, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	target, err := filepath.Abs(filename)
	if err != nil {
		return "", err
	}
	name, err := filepath.Rel(absolute, target)
	return filepath.ToSlash(name), err
}

// Say writes one report line. A write that fails has no reader left to tell.
func Say(out io.Writer, format string, parts ...any) {
	_, _ = fmt.Fprintf(out, format, parts...)
}

// Fail writes that the check of tool could not run, and returns the exit code of a failed check.
func Fail(out io.Writer, tool string, err error) int {
	Say(out, "check:%s FAIL %v\n", tool, err)
	return 1
}

// Finding is one thing a check found: the baseline line that holds it, and the text that reports it.
type Finding struct {
	Key     string
	Message string
}

// Report is the outcome of one check against its baseline file.
type Report struct {
	Check    Check
	Path     string
	Shape    string
	Found    []Finding
	Summary  string
	PruneCmd string
}

// Run writes to out the findings the baseline does not hold, then the pattern that fixes them, and the
// baseline lines whose finding is gone. With prune it first deletes the gone lines, or writes the
// baseline when none exists.
func Run(out io.Writer, report Report, prune bool) int {
	tool := string(report.Check)
	if lacksPattern(out, tool, []Guard{report.Check}) {
		return 1
	}
	held, err := baseline.Read(report.Path, report.Shape)
	if err != nil {
		return Fail(out, tool, err)
	}
	exists, err := baseline.Exists(report.Path)
	if err != nil {
		return Fail(out, tool, err)
	}
	keys := make([]string, len(report.Found))
	for i, finding := range report.Found {
		keys[i] = finding.Key
	}
	if prune && !exists {
		slices.Sort(keys)
		if err := baseline.Write(report.Path, slices.Compact(keys)); err != nil {
			return Fail(out, tool, err)
		}
		Say(out, "check:%s baseline written: %d lines\n", tool, len(report.Found))
		return 0
	}
	added, stale := baseline.Ratchet(keys, held)
	if prune && len(stale) > 0 {
		kept := slices.DeleteFunc(slices.Clone(held), func(line string) bool { return slices.Contains(stale, line) })
		if err := baseline.Write(report.Path, kept); err != nil {
			return Fail(out, tool, err)
		}
		Say(out, "check:%s pruned %d lines gone from the code\n", tool, len(stale))
		stale = nil
	}
	return verdict(out, report, added, stale)
}

// verdict writes each added finding, the pattern that fixes them, and each stale baseline line, and
// returns the exit code.
func verdict(out io.Writer, report Report, added, stale []string) int {
	tool := string(report.Check)
	for _, finding := range report.Found {
		if slices.Contains(added, finding.Key) {
			Say(out, "check:%s FAIL %s\n", tool, finding.Message)
		}
	}
	if len(added) > 0 {
		Explain(out, tool, report.Check)
	}
	for _, line := range stale {
		Say(out, "check:%s FAIL %s: gone from the code; run %s\n", tool, line, report.PruneCmd)
	}
	if len(added) > 0 || len(stale) > 0 {
		Say(out, "check:%s FAIL %d new findings, %d stale baseline lines. A baseline never gains a line.\n", tool, len(added), len(stale))
		return 1
	}
	Say(out, "check:%s ok: %s\n", tool, report.Summary)
	return 0
}

// Tally is how many times a check found the thing its key names.
type Tally struct {
	Key   string
	Count int
}

func (t Tally) line() string { return t.Key + " " + strconv.Itoa(t.Count) }

// parseTally reads one "<key> <count>" line of a baseline file.
func parseTally(line string) (Tally, error) {
	cut := strings.LastIndex(line, " ")
	if cut <= 0 {
		return Tally{}, fmt.Errorf("%q has no count after its key", line)
	}
	count, err := strconv.Atoi(line[cut+1:])
	if err != nil || count <= 0 {
		return Tally{}, fmt.Errorf("%q does not end in a count above zero", line)
	}
	return Tally{Key: line[:cut], Count: count}, nil
}

// Counted is a tally a check took from the code, with the guard whose pattern fixes it.
type Counted struct {
	Tally
	Guard Guard
}

// Counts is the outcome of one check whose baseline holds a count for each key, as "<key> <count>" lines.
type Counts struct {
	Tool     string
	Path     string
	Shape    string
	Found    []Counted
	Summary  string
	PruneCmd string
	// Scope is the package directories the count covers. Empty means the whole module. A baseline line
	// of a directory outside the scope is kept as it is.
	Scope []string
}

// RunCounts fails when a key counts more than its baseline line, and writes the pattern of each guard
// that rose. It fails too when a count fell while the baseline holds the old count. With prune it writes
// the current counts; a count that rose keeps its held line and still fails.
func RunCounts(out io.Writer, report Counts, prune bool) int {
	if lacksPattern(out, report.Tool, guardsOf(report.Found)) {
		return 1
	}
	held, err := readTallies(report.Path, report.Shape)
	if err != nil {
		return Fail(out, report.Tool, err)
	}
	exists, err := baseline.Exists(report.Path)
	if err != nil {
		return Fail(out, report.Tool, err)
	}
	held, outside := splitByScope(held, report.Scope)
	rose, fell := compareTallies(report.Found, held)
	if prune && (!exists || len(rose) == 0) {
		if err := baseline.Write(report.Path, withLines(tallyLines(report.Found), outside)); err != nil {
			return Fail(out, report.Tool, err)
		}
		Say(out, "check:%s baseline written: %d lines, %d lower\n", report.Tool, len(report.Found), len(fell))
		return 0
	}
	if prune {
		if err := baseline.Write(report.Path, withLines(loweredLines(report.Found, rose, held), outside)); err != nil {
			return Fail(out, report.Tool, err)
		}
		Say(out, "check:%s baseline written: %d lower, %d still above\n", report.Tool, len(fell), len(rose))
		return countVerdict(out, report, rose, nil)
	}
	return countVerdict(out, report, rose, fell)
}

// splitByScope splits the held tallies into those of a directory in scope and those outside it. A key
// starts with its directory and a space. An empty scope holds every tally.
func splitByScope(held []Tally, scope []string) (inside, outside []Tally) {
	if len(scope) == 0 {
		return held, nil
	}
	for _, tally := range held {
		dir, _, _ := strings.Cut(tally.Key, " ")
		if slices.Contains(scope, dir) {
			inside = append(inside, tally)
		} else {
			outside = append(outside, tally)
		}
	}
	return inside, outside
}

// withLines is lines plus the line of each kept tally, sorted.
func withLines(lines []string, kept []Tally) []string {
	for _, tally := range kept {
		lines = append(lines, tally.line())
	}
	slices.Sort(lines)
	return lines
}

// loweredLines is the baseline to write while some counts rose: each count the code holds now, except
// that a count that rose keeps its held line, so it still fails until the code is fixed.
func loweredLines(found, rose []Counted, held []Tally) []string {
	heldCounts := countByKey(held)
	risen := make(map[string]bool, len(rose))
	for _, counted := range rose {
		risen[counted.Key] = true
	}
	lines := make([]string, 0, len(found))
	for _, counted := range found {
		switch {
		case !risen[counted.Key]:
			lines = append(lines, counted.line())
		case heldCounts[counted.Key] > 0:
			lines = append(lines, Tally{Key: counted.Key, Count: heldCounts[counted.Key]}.line())
		}
	}
	slices.Sort(lines)
	return lines
}

// countVerdict writes each count that rose, the pattern of each guard that rose, and each count that
// fell, and returns the exit code.
func countVerdict(out io.Writer, report Counts, rose []Counted, fell []Tally) int {
	for _, counted := range rose {
		Say(out, "check:%s FAIL %s: above the baseline. Never raise the baseline.\n", report.Tool, counted.line())
	}
	for _, guard := range guardsOf(rose) {
		Explain(out, report.Tool, guard)
	}
	for _, tally := range fell {
		Say(out, "check:%s FAIL %s: the count fell; run %s\n", report.Tool, tally.line(), report.PruneCmd)
	}
	if len(rose) > 0 || len(fell) > 0 {
		return 1
	}
	Say(out, "check:%s ok: %s\n", report.Tool, report.Summary)
	return 0
}

// LandCounts writes the first baseline lines of one guard: the counts the code holds now. A guard lands
// one time, in the change that adds it, so a guard that holds a baseline line is refused.
func LandCounts(out io.Writer, report Counts, guard Guard) int {
	if lacksPattern(out, report.Tool, []Guard{guard}) {
		return 1
	}
	held, err := readTallies(report.Path, report.Shape)
	if err != nil {
		return Fail(out, report.Tool, err)
	}
	heldCounts := countByKey(held)
	lines := make([]string, len(held))
	for i, tally := range held {
		lines[i] = tally.line()
	}
	landed := 0
	for _, each := range report.Found {
		if each.Guard != guard {
			continue
		}
		if _, holds := heldCounts[each.Key]; holds {
			Say(out, "check:%s FAIL %v holds the baseline line %q. A guard lands one time.\n", report.Tool, guard, each.Key)
			Explain(out, report.Tool, guard)
			return 1
		}
		lines = append(lines, each.line())
		landed++
	}
	slices.Sort(lines)
	if err := baseline.Write(report.Path, lines); err != nil {
		return Fail(out, report.Tool, err)
	}
	Say(out, "check:%s landed %v: %d lines. Each later finding fails.\n", report.Tool, guard, landed)
	return 0
}

// lacksPattern writes each guard that has no pattern, and reports whether one lacks it.
func lacksPattern(out io.Writer, tool string, guards []Guard) bool {
	lacks := false
	for _, guard := range guards {
		if _, known := guard.Pattern(); !known {
			lacks = !Explain(out, tool, guard) || lacks
		}
	}
	return lacks
}

// guardsOf is each guard of counted one time, in the order of counted.
func guardsOf(counted []Counted) []Guard {
	guards := []Guard{}
	for _, each := range counted {
		if !slices.Contains(guards, each.Guard) {
			guards = append(guards, each.Guard)
		}
	}
	return guards
}

// readTallies reads the baseline at path. A line that is no "<key> <count>" is an error, not a zero.
func readTallies(path string, shape string) ([]Tally, error) {
	lines, err := baseline.Read(path, shape)
	if err != nil {
		return nil, err
	}
	tallies := make([]Tally, len(lines))
	for i, line := range lines {
		if tallies[i], err = parseTally(line); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	return tallies, nil
}

// tallyLines is each counted tally as its baseline line, sorted.
func tallyLines(counted []Counted) []string {
	lines := make([]string, len(counted))
	for i, each := range counted {
		lines[i] = each.line()
	}
	slices.Sort(lines)
	return lines
}

// compareTallies splits current into the tallies that rose above held, and the held tallies whose count
// fell or whose key is gone.
func compareTallies(current []Counted, held []Tally) (rose []Counted, fell []Tally) {
	heldCounts, currentCounts := countByKey(held), map[string]int{}
	for _, counted := range current {
		currentCounts[counted.Key] = counted.Count
		if counted.Count > heldCounts[counted.Key] {
			rose = append(rose, counted)
		}
	}
	for _, tally := range held {
		if currentCounts[tally.Key] < tally.Count {
			fell = append(fell, tally)
		}
	}
	return rose, fell
}

func countByKey(tallies []Tally) map[string]int {
	byKey := make(map[string]int, len(tallies))
	for _, tally := range tallies {
		byKey[tally.Key] = tally.Count
	}
	return byKey
}
