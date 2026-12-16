package status_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTableParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/table.ts") {
		switch call.Fn {
		case "ownerLabel":
			parity.Same(t, call, status.OwnerLabel(parity.Arg[status.StatusRow](t, call, 0), parity.Arg[status.FleetNames](t, call, 1)))
		case "renderStatusTable":
			options := parity.Arg[struct {
				Host     bool                   `json:"host"`
				Columns  []string               `json:"columns"`
				CallerId orchd.Optional[string] `json:"callerId"`
			}](t, call, 2)
			now := parity.Arg[float64](t, call, 3)
			parity.Same(t, call, status.RenderStatusTable(parity.Arg[status.FleetStatus](t, call, 0), parity.Arg[status.TableFlags](t, call, 1), options.Host, options.Columns, options.CallerId, now))
		case "formatStatusTable":
			parity.Same(t, call, status.FormatStatusTable(parity.Arg[status.FleetStatus](t, call, 0), parity.Arg[status.StatusTableOptions](t, call, 1)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
