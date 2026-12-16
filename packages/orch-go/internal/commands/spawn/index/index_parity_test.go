package index_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLaunchBudgetMsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/spawn/index.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "launchBudgetMs":
				settings := parity.Arg[types.OrchSettings](t, call, 0)
				agents := parity.Arg[int](t, call, 1)
				worktree := parity.Arg[bool](t, call, 2)
				parity.Same(t, call, index.LaunchBudgetMs(settings, agents, worktree))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
