// exported measures how much of each package's exported surface another package uses. An exported name
// that no other package refers to in non-test code is implementation that leaked into the interface. Each
// package's count of test-only and unused-outside names lives in exported-baseline.json, which only shrinks.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/BryanCE/orch/packages/orch-go/tools/baseline"
)

func main() {
	path := flag.String("baseline", "exported-baseline.json", "the leaked names per package that predate the gate")
	prune := flag.Bool("prune", false, "lower the baseline to the current counts, or create it")
	list := flag.Bool("list", false, "list each test-only and unused-outside name")
	flag.Parse()
	os.Exit(check(".", *path, *prune, *list, os.Stdout))
}

// check measures the module at root, writes the report to out, and returns the exit code.
func check(root string, baselinePath string, prune bool, list bool, out io.Writer) int {
	names, err := measure(root)
	if err != nil {
		fmt.Fprintf(out, "check:exported FAIL %v\n", err)
		return 1
	}
	writeReport(out, names, list)
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	return ratchet(out, baselinePath, leakedPerPackage(names), prune)
}

// writeReport writes one row per package, sorted by unused-outside, then the totals, then each leaked name when list is set.
func writeReport(out io.Writer, names []name, list bool) {
	rows := tally(names)
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "dir\texported\tused\ttest-only\tunused-outside")
	for _, row := range rows {
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%d\n", row.dir, row.count(), row.used, row.testOnly, row.unusedOutside)
	}
	var total counts
	for _, row := range rows {
		total.used += row.used
		total.testOnly += row.testOnly
		total.unusedOutside += row.unusedOutside
	}
	fmt.Fprintf(table, "total\t%d\t%d\t%d\t%d\n", total.count(), total.used, total.testOnly, total.unusedOutside)
	table.Flush()
	if !list {
		return
	}
	for _, leaked := range names {
		if leaked.class != used {
			fmt.Fprintf(out, "%s:%d %s %s\n", leaked.file, leaked.line, leaked.class, leaked.label)
		}
	}
}

// leakedPerPackage is each package's count of test-only plus unused-outside names, as "<dir> <count>" lines.
func leakedPerPackage(names []name) []string {
	lines := []string{}
	for _, row := range tally(names) {
		if leaked := row.testOnly + row.unusedOutside; leaked > 0 {
			lines = append(lines, row.dir+" "+strconv.Itoa(leaked))
		}
	}
	slices.Sort(lines)
	return lines
}

// ratchet fails when a package leaks more names than the baseline holds, and with prune lowers the baseline.
func ratchet(out io.Writer, baselinePath string, current []string, prune bool) int {
	held, err := baseline.Read(baselinePath, `"<dir> <count>"`)
	if err != nil {
		fmt.Fprintf(out, "check:exported FAIL %v\n", err)
		return 1
	}
	_, statErr := os.Stat(baselinePath)
	rose, fell := compare(current, held)
	if prune && (os.IsNotExist(statErr) || (len(rose) == 0 && len(fell) > 0)) {
		if err := baseline.Write(baselinePath, current); err != nil {
			fmt.Fprintf(out, "check:exported FAIL %v\n", err)
			return 1
		}
		fmt.Fprintf(out, "check:exported baseline written: %d packages\n", len(current))
		return 0
	}
	for _, line := range rose {
		fmt.Fprintf(out, "check:exported FAIL %s: more names leak than the baseline holds. Unexport them or use them from another package. Never raise the baseline.\n", line)
	}
	for _, line := range fell {
		fmt.Fprintf(out, "check:exported FAIL %s: fewer names leak now; run go run ./tools/exported -prune\n", line)
	}
	if len(rose) > 0 || len(fell) > 0 {
		return 1
	}
	fmt.Fprintf(out, "check:exported ok: %d packages in the baseline\n", len(held))
	return 0
}

// compare splits current into the lines of packages whose count rose above held, and the held lines of
// packages whose count fell or vanished.
func compare(current, held []string) (rose, fell []string) {
	heldCounts := countsByDir(held)
	currentCounts := countsByDir(current)
	for _, line := range current {
		dir, count := splitLine(line)
		if count > heldCounts[dir] {
			rose = append(rose, line)
		}
	}
	for _, line := range held {
		dir, count := splitLine(line)
		if currentCounts[dir] < count {
			fell = append(fell, line)
		}
	}
	return rose, fell
}

func countsByDir(lines []string) map[string]int {
	byDir := map[string]int{}
	for _, line := range lines {
		dir, count := splitLine(line)
		byDir[dir] = count
	}
	return byDir
}

// splitLine is the directory and the count of a "<dir> <count>" line.
func splitLine(line string) (string, int) {
	cut := strings.LastIndex(line, " ")
	count, _ := strconv.Atoi(line[cut+1:])
	return line[:cut], count
}
