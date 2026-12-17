//go:build !windows

package util

import (
	"context"
	"runtime"
	"strconv"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// psFieldTimeout bounds one ps read on a system with no /proc.
const psFieldTimeout = 5 * time.Second

// PsField reads one ps column of a process, absent when ps fails or prints nothing.
func PsField(ctx context.Context, runner run.Runner, pid int, field string) (string, bool) {
	ctx, cancel := context.WithTimeout(ctx, psFieldTimeout)
	defer cancel()
	output, err := runner(ctx, run.Command{Name: "ps", Args: []string{"-o", field + "=", "-p", strconv.Itoa(pid)}})
	if err != nil {
		return "", false
	}
	trimmed := js.Trim(string(output))
	return trimmed, trimmed != ""
}

// StartToken reads the start token of a process from the operating system here: its start ticks on
// Linux, its start time from ps on a system with no /proc.
func StartToken(ctx context.Context, pid int) (string, bool) {
	if runtime.GOOS == "linux" {
		fields, ok := LinuxStatFields(pid)
		if !ok || len(fields) <= 19 {
			return "", false
		}
		return fields[19], true
	}
	return PsField(ctx, run.Exec, pid, "lstart")
}
