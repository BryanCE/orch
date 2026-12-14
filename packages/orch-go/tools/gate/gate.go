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

// Fail writes that the check of tool could not run, and returns the exit code of a failed check. A write
// that fails has no reader left to tell.
func Fail(out io.Writer, tool string, err error) int {
	_, _ = fmt.Fprintf(out, "check:%s FAIL %v\n", tool, err)
	return 1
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

// Run writes to out the findings the baseline does not hold, and the baseline lines whose finding is gone.
// With prune it first deletes the gone lines, or writes the baseline when none exists.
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
	exists, err := baseline.Exists(report.Path)
	if err != nil {
		fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
		return 1
	}
	if prune && !exists {
		slices.Sort(keys)
		if err := baseline.Write(report.Path, slices.Compact(keys)); err != nil {
			fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
			return 1
		}
		fmt.Fprintf(out, "check:%s baseline written: %d lines\n", report.Tool, len(report.Found))
		return 0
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

// Counts is the outcome of one check whose baseline holds a count for each key, as "<key> <count>" lines.
type Counts struct {
	Tool     string
	Path     string
	Shape    string
	Found    []Tally
	Summary  string
	Rose     string
	PruneCmd string
}

// RunCounts fails when a key counts more than its baseline line, or less while the baseline holds the old
// count. With prune it writes the current counts when none rose, or when no baseline exists.
func RunCounts(out io.Writer, report Counts, prune bool) int {
	held, err := readTallies(report.Path, report.Shape)
	if err != nil {
		fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
		return 1
	}
	exists, err := baseline.Exists(report.Path)
	if err != nil {
		fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
		return 1
	}
	rose, fell := compareTallies(report.Found, held)
	if prune && (!exists || len(rose) == 0) {
		if err := baseline.Write(report.Path, tallyLines(report.Found)); err != nil {
			fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
			return 1
		}
		fmt.Fprintf(out, "check:%s baseline written: %d lines, %d lower\n", report.Tool, len(report.Found), len(fell))
		return 0
	}
	for _, tally := range rose {
		fmt.Fprintf(out, "check:%s FAIL %s: above the baseline. %s Never raise the baseline.\n", report.Tool, tally.line(), report.Rose)
	}
	for _, tally := range fell {
		fmt.Fprintf(out, "check:%s FAIL %s: the count fell; run %s\n", report.Tool, tally.line(), report.PruneCmd)
	}
	if len(rose) > 0 || len(fell) > 0 {
		return 1
	}
	fmt.Fprintf(out, "check:%s ok: %s\n", report.Tool, report.Summary)
	return 0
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

// tallyLines is each tally as its baseline line, sorted.
func tallyLines(tallies []Tally) []string {
	lines := make([]string, len(tallies))
	for i, tally := range tallies {
		lines[i] = tally.line()
	}
	slices.Sort(lines)
	return lines
}

// compareTallies splits current into the tallies that rose above held, and the held tallies whose count
// fell or whose key is gone.
func compareTallies(current, held []Tally) (rose, fell []Tally) {
	heldCounts, currentCounts := countByKey(held), countByKey(current)
	for _, tally := range current {
		if tally.Count > heldCounts[tally.Key] {
			rose = append(rose, tally)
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
