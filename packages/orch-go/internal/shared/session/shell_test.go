package session_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestShellParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/shell.ts") {
		switch c.Fn {
		case "shellCommand":
			parity.Same(t, c, session.ShellCommand(parity.Arg[types.ShellDialect](t, c, 0), parity.Arg[[]string](t, c, 1)))
		case "shellLaunchLine":
			parity.Same(t, c, session.ShellLaunchLine(parity.Arg[types.ShellDialect](t, c, 0), parity.Arg[[]string](t, c, 1), parity.Arg[map[string]string](t, c, 2), parity.Arg[[]string](t, c, 3)))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
