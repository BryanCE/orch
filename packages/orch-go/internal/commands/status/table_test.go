package status

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTableParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/table.ts") {
		switch call.Fn {
		case "ownerLabel":
			parity.Same(t, call, OwnerLabel(parity.Arg[StatusRow](t, call, 0), parity.Arg[FleetNames](t, call, 1)))
		case "renderStatusTable":
			options := parity.Arg[struct {
				Host     bool     `json:"host"`
				Columns  []string `json:"columns"`
				CallerId *string  `json:"callerId"`
			}](t, call, 2)
			parity.Same(t, call, RenderStatusTable(parity.Arg[FleetStatus](t, call, 0), parity.Arg[TableFlags](t, call, 1), options.Host, options.Columns, options.CallerId))
		case "formatStatusTable":
			parity.Same(t, call, FormatStatusTable(parity.Arg[FleetStatus](t, call, 0), parity.Arg[StatusTableOptions](t, call, 1)))
		case "localStatusTable":
			parity.Same(t, call, LocalStatusTable(parity.Arg[FleetStatus](t, call, 0), parity.Arg[bool](t, call, 1)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
