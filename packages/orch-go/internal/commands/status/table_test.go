package status

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTableParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/table.ts") {
		switch call.Fn {
		case "ownerLabel":
			parity.Same(t, call, OwnerLabel(parity.Arg[statusRow](t, call, 0), parity.Arg[fleetNames](t, call, 1)))
		case "renderStatusTable":
			options := parity.Arg[struct {
				Host     bool                   `json:"host"`
				Columns  []string               `json:"columns"`
				CallerId orchd.Optional[string] `json:"callerId"`
			}](t, call, 2)
			now := parity.Arg[float64](t, call, 3)
			parity.Same(t, call, RenderStatusTable(parity.Arg[FleetStatus](t, call, 0), parity.Arg[tableFlags](t, call, 1), options.Host, options.Columns, options.CallerId, now))
		case "formatStatusTable":
			parity.Same(t, call, FormatStatusTable(parity.Arg[FleetStatus](t, call, 0), parity.Arg[statusTableOptions](t, call, 1)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
