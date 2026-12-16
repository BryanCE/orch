package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRunsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/runs.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "formatCost":
				var cost orchd.Optional[float64]
				if len(call.Args) > 0 && string(call.Args[0]) != "null" {
					cost = parity.Arg[orchd.Optional[float64]](t, call, 0)
				}
				parity.Same(t, call, commands.FormatCost(cost))
			case "renderRuns":
				runs := parity.Arg[[]orchd.RunRecord](t, call, 0)
				parity.Same(t, call, commands.RenderRuns(runs))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
