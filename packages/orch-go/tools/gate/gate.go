// Package gate is what the check tools share: reporting findings, or counts, against a baseline that
// only shrinks.
package gate

import (
	"fmt"
	"io"
	"os"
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

// Run writes the findings the baseline does not hold, and the baseline lines whose finding is gone from the code, to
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

// Counts is the outcome of one check whose baseline holds a count for each key, as "<key> <count>" lines.
type Counts struct {
	Tool     string
	Path     string
	Shape    string
	Lines    []string
	Summary  string
	Rose     string
	PruneCmd string
}

// RunCounts fails when a key counts more than its baseline line, or less while the baseline holds the old
// count. With prune it writes the current counts when none rose, or when no baseline exists.
func RunCounts(out io.Writer, report Counts, prune bool) int {
	held, err := baseline.Read(report.Path, report.Shape)
	if err != nil {
		fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
		return 1
	}
	_, statErr := os.Stat(report.Path)
	rose, fell := compareCounts(report.Lines, held)
	if prune && (os.IsNotExist(statErr) || len(rose) == 0) {
		if err := baseline.Write(report.Path, report.Lines); err != nil {
			fmt.Fprintf(out, "check:%s FAIL %v\n", report.Tool, err)
			return 1
		}
		fmt.Fprintf(out, "check:%s baseline written: %d lines, %d lower\n", report.Tool, len(report.Lines), len(fell))
		return 0
	}
	for _, line := range rose {
		fmt.Fprintf(out, "check:%s FAIL %s: above the baseline. %s Never raise the baseline.\n", report.Tool, line, report.Rose)
	}
	for _, line := range fell {
		fmt.Fprintf(out, "check:%s FAIL %s: the count fell; run %s\n", report.Tool, line, report.PruneCmd)
	}
	if len(rose) > 0 || len(fell) > 0 {
		return 1
	}
	fmt.Fprintf(out, "check:%s ok: %s\n", report.Tool, report.Summary)
	return 0
}

// compareCounts splits current into the lines whose count rose above held, and the held lines whose count
// fell or vanished.
func compareCounts(current, held []string) (rose, fell []string) {
	heldCounts, currentCounts := countsByKey(held), countsByKey(current)
	for _, line := range current {
		if key, count := splitCount(line); count > heldCounts[key] {
			rose = append(rose, line)
		}
	}
	for _, line := range held {
		if key, count := splitCount(line); currentCounts[key] < count {
			fell = append(fell, line)
		}
	}
	return rose, fell
}

func countsByKey(lines []string) map[string]int {
	byKey := map[string]int{}
	for _, line := range lines {
		key, count := splitCount(line)
		byKey[key] = count
	}
	return byKey
}

// splitCount is the key and the count of a "<key> <count>" line.
func splitCount(line string) (string, int) {
	cut := strings.LastIndex(line, " ")
	count, _ := strconv.Atoi(line[cut+1:])
	return line[:cut], count
}
