package status_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStatusFetchParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/fetch.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "normalizeStatusRow":
				row := parity.Arg[status.StatusRow](t, call, 0)
				parity.Same(t, call, status.NormalizeStatusRow(row))
			case "rowCounts":
				rows := parity.Arg[[]status.StatusRow](t, call, 0)
				callerId := parity.Arg[orchd.Optional[string]](t, call, 1)
				got := status.RowCounts(rows, callerId)
				parity.Same(t, call, map[string]any{
					"alive":     got.Alive,
					"otherLive": got.OtherLive,
					"roots": map[string]any{
						"terminals": map[string]any{"yours": got.Roots.Terminals.Yours, "others": got.Roots.Terminals.Others},
						"sessions":  map[string]any{"yours": got.Roots.Sessions.Yours, "others": got.Roots.Sessions.Others},
					},
					"backendAnswered": got.BackendAnswered,
				})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
