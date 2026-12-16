package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestFleetNamesParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/daemon/server/fleet-rows.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "fleetNames":
				rows := parity.Arg[[]orchd.StatusRow](t, call, 0)
				views := parity.Arg[map[string]orchd.AgentView](t, call, 1)
				spaces := parity.Arg[map[string]string](t, call, 2)
				parity.Same(t, call, server.FleetNames(rows, views, spaces))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
