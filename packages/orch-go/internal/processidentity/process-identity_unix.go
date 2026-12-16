//go:build !windows

package processidentity

import (
	"runtime"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func parentPid(pid int) (int, bool) {
	var raw string
	var ok bool
	if runtime.GOOS == "linux" {
		fields, found := util.LinuxStatFields(pid)
		if found && len(fields) > 1 {
			raw, ok = fields[1], true
		}
	} else {
		raw, ok = util.PsField(pid, "ppid")
	}
	parent, err := strconv.Atoi(raw)
	return parent, ok && err == nil && parent > 0
}

// AncestorPids returns pids above a process, nearest first.
func AncestorPids(pid int) []int {
	var chain []int
	for parent, ok := parentPid(pid); ok && parent != pid && !contains(chain, parent); parent, ok = parentPid(parent) {
		chain = append(chain, parent)
	}
	return chain
}

func contains(values []int, v int) bool {
	for _, item := range values {
		if item == v {
			return true
		}
	}
	return false
}
