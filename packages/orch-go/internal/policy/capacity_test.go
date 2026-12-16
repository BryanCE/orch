package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCapacityParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/capacity.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "packsUsed":
				parity.Same(t, call, policy.PacksUsed(parity.Arg[orchd.FleetCapacity](t, call, 0)))
			case "liveSpawnCounts":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				presence := parity.Arg[map[string]*orchd.PresenceEntry](t, call, 1)
				parity.Same(t, call, policy.LiveSpawnCounts(views, presence))
			case "fleetCapacity":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				presence := parity.Arg[map[string]*orchd.PresenceEntry](t, call, 1)
				settings := parity.Arg[policy.CapacitySettings](t, call, 2)
				host := parity.Arg[orchd.HostIdentity](t, call, 3)
				parity.Same(t, call, policy.FleetCapacityOf(views, presence, settings, host))
			case "scopeCapacity":
				held := parity.Arg[policy.HeldCapacity](t, call, 0)
				scope := parity.Arg[policy.CapacityScope](t, call, 1)
				parity.Same(t, call, policy.ScopeCapacity(held, scope))
			case "computeFleetCapacity":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				presence := parity.Arg[map[string]*orchd.PresenceEntry](t, call, 1)
				settings := parity.Arg[policy.CapacitySettings](t, call, 2)
				host := parity.Arg[orchd.HostIdentity](t, call, 3)
				scope := parity.Arg[policy.CapacityScope](t, call, 4)
				parity.Same(t, call, policy.ComputeFleetCapacity(views, presence, settings, host, scope))
			case "formatCapacityLine":
				capacity := parity.Arg[policy.FleetCapacity](t, call, 0)
				selfID := optionalArg[orchd.Optional[string]](t, call, 1)
				parity.Same(t, call, policy.FormatCapacityLine(capacity, selfID))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
