package processidentity

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// AncestorPids returns pids above a process, nearest first, from one snapshot of the process table.
func AncestorPids(_ context.Context, pid int) []int {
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
