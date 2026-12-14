package processidentity

import (
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// A start token on Windows is the process's start time in the ticks of a .NET local DateTime: 100
// nanoseconds each, counted from year 1, in local time. The TypeScript orch reads the same number.
const (
	ticksPerSecond = 10_000_000
	ticksToUnixEra = 621_355_968_000_000_000
)

// probeStartToken reads the start token of a process from the kernel.
func probeStartToken(pid int) (string, bool) {
	created, ok := util.ProcessCreated(pid)
	if !ok {
		return "", false
	}
	_, offset := created.Local().Zone()
	ticks := created.UnixNano()/100 + ticksToUnixEra + int64(offset)*ticksPerSecond
	return strconv.FormatInt(ticks, 10), true
}

// AncestorPids returns pids above a process, nearest first, from one snapshot of the process table.
func AncestorPids(pid int) []int {
	parents, ok := util.ProcessParents()
	if !ok {
		return nil
	}
	var chain []int
	seen := map[int]bool{}
	for parent, listed := parents[pid]; listed && parent > 0 && !seen[parent]; parent, listed = parents[parent] {
		seen[parent] = true
		chain = append(chain, parent)
	}
	return chain
}
