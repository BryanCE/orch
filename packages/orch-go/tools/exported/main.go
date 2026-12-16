// exported measures how much of each package's exported surface another package uses. An exported name
// that no other package refers to in non-test code is implementation that leaked into the interface. Each
// package's count of test-only and unused-outside names lives in exported-baseline.json, which only shrinks.
package exported

import (
	"fmt"
	"io"
	"path/filepath"
	"text/tabwriter"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// check loads the module at root and measures it.
func check(root string, baselinePath string, prune bool, list bool, out io.Writer) int {
	module, err := loader.LoadModule(root)
	if err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
		return 1
	}
	return Check(module, baselinePath, prune, list, out)
}

// Check measures module, writes the report to out, and returns the exit code. With list it also writes
// the table of every package and each leaked name.
func Check(module loader.Module, baselinePath string, prune bool, list bool, out io.Writer) int {
	names, err := measure(module)
	if err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
		return 1
	}
	if list {
		writeReport(out, names)
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(module.Root, baselinePath)
	}
	leaked := leakedPerPackage(names)
	return gate.RunCounts(out, gate.Counts{
		Tool:     "exported",
		Path:     baselinePath,
		Shape:    `"<dir> <count>"`,
		Found:    leaked,
		Summary:  fmt.Sprintf("%d packages leak a name", len(leaked)),
		PruneCmd: "go run ./tools/typed -prune",
	}, prune)
}

// writeReport writes one row per package, sorted by unused-outside, then the totals, then each leaked name.
func writeReport(out io.Writer, names []name) {
	rows := tally(names)
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	gate.Say(table, "dir\texported\tused\ttest-only\tunused-outside\n")
	for _, row := range rows {
		gate.Say(table, "%s\t%d\t%d\t%d\t%d\n", row.dir, row.count(), row.used, row.testOnly, row.unusedOutside)
	}
	var total counts
	for _, row := range rows {
		total.used += row.used
		total.testOnly += row.testOnly
		total.unusedOutside += row.unusedOutside
	}
	gate.Say(table, "total\t%d\t%d\t%d\t%d\n", total.count(), total.used, total.testOnly, total.unusedOutside)
	if err := table.Flush(); err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
	}
	for _, leaked := range names {
		if leaked.class != used {
			gate.Say(out, "%s:%d %s %s\n", leaked.file, leaked.line, leaked.class, leaked.label)
		}
	}
}

// leakedPerPackage is each package's count of unused-outside names, keyed by its directory. A test-only name
// stays exported: tests in another package use it, as Go's shared test helpers do.
func leakedPerPackage(names []name) []gate.Counted {
	leaked := []gate.Counted{}
	for _, row := range tally(names) {
		if count := row.unusedOutside; count > 0 {
			leaked = append(leaked, gate.Counted{Tally: gate.Tally{Key: row.dir, Count: count}, Guard: gate.CheckExported})
		}
	}
	return leaked
}
