package policy

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCapacityParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/capacity.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "packsUsed":
				parity.Same(t, call, PacksUsed(parity.Arg[orchd.FleetCapacity](t, call, 0)))
			case "liveSpawnCounts":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				presence := parity.Arg[map[string]*orchd.PresenceEntry](t, call, 1)
				parity.Same(t, call, LiveSpawnCounts(views, presence))
			case "fleetCapacity":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				presence := parity.Arg[map[string]*orchd.PresenceEntry](t, call, 1)
				settings := parity.Arg[CapacitySettings](t, call, 2)
				host := parity.Arg[orchd.HostIdentity](t, call, 3)
				parity.Same(t, call, FleetCapacityOf(views, presence, settings, host))
			case "scopeCapacity":
				held := parity.Arg[HeldCapacity](t, call, 0)
				scope := parity.Arg[CapacityScope](t, call, 1)
				parity.Same(t, call, ScopeCapacity(held, scope))
			case "computeFleetCapacity":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				presence := parity.Arg[map[string]*orchd.PresenceEntry](t, call, 1)
				settings := parity.Arg[CapacitySettings](t, call, 2)
				host := parity.Arg[orchd.HostIdentity](t, call, 3)
				scope := parity.Arg[CapacityScope](t, call, 4)
				parity.Same(t, call, ComputeFleetCapacity(views, presence, settings, host, scope))
			case "formatCapacityLine":
				capacity := parity.Arg[FleetCapacity](t, call, 0)
				selfID := optionalArg[orchd.Optional[string]](t, call, 1)
				parity.Same(t, call, FormatCapacityLine(capacity, selfID))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
