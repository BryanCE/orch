package verbs_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestFormatHostsTableParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/commands/host.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "formatHostsTable":
				hosts := parity.Arg[[]orchd.HostLinkView](t, call, 0)
				local := parity.Arg[verbs.LocalBuild](t, call, 1)
				now := parity.Arg[float64](t, call, 2)
				parity.Same(t, call, verbs.FormatHostsTable(hosts, local, now))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
