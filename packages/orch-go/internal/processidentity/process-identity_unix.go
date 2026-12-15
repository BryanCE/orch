//go:build !windows

package processidentity

import (
	"context"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func readProcessField(command string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, command, args...).Output()
	if err != nil {
		return "", false
	}
	value := js.Trim(string(output))
	return value, value != ""
}

// probeStartToken reads the start token of a process: its start ticks on Linux, its start time from ps
// on a system with no /proc.
func probeStartToken(pid int) (string, bool) {
	if runtime.GOOS == "linux" {
		fields, ok := util.LinuxStatFields(pid)
		if !ok || len(fields) <= 19 {
			return "", false
		}
		return fields[19], true
	}
	return readProcessField("ps", "-o", "lstart=", "-p", strconv.Itoa(pid))
}

func parentPid(pid int) (int, bool) {
	var raw string
	var ok bool
	if runtime.GOOS == "linux" {
		fields, found := util.LinuxStatFields(pid)
		if found && len(fields) > 1 {
			raw, ok = fields[1], true
		}
	} else {
		raw, ok = readProcessField("ps", "-o", "ppid=", "-p", strconv.Itoa(pid))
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
