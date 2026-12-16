// Package doctor contains shared doctor checks.
package doctor

import (
	"context"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// commandOutput runs a command and returns its successful output or its error text.
func commandOutput(ctx context.Context, command string, args []string, runner run.Runner) (bool, string) {
	out, err := runner(ctx, run.Command{Name: command, Args: args})
	if err != nil {
		if len(out) == 0 {
			return false, err.Error()
		}
		return false, strings.TrimSpace(string(out))
	}
	return true, strings.TrimSpace(string(out))
}
