package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"
)

func TestCommandPathsParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/policy/command-paths.ts") {
		switch call.Fn {
		case "hasFixedPath":
			parity.Same(t, call, policy.FixedPathPattern.MatchString(parity.Arg[string](t, call, 0)))
		case "windowsPath":
			parity.Same(t, call, policy.WindowsPath(parity.Arg[string](t, call, 0), optionalArg[*string](t, call, 1)))
		case "commandIn":
			parity.Same(t, call, policy.CommandIn(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), optionalArg[*string](t, call, 2)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
