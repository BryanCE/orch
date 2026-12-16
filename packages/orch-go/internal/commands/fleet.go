// The fleet as orchd holds it: one RPC answers views, presence and entities.
// A command reads it once and passes the snapshot down; nothing memoizes it.
package commands

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// FleetSnapshot is the fleet as orchd answers one read of it.
type FleetSnapshot = wire.FleetResult

// ReadCallerFleet resolves the caller and reads the fleet, enforcing the operator-only all override.
func ReadCallerFleet(ctx context.Context, out *output.Output, services types.DaemonClient, all bool) (CallerSelf, FleetSnapshot, error) {
	self, err := WhoAmI(ctx, out, services)
	if err != nil {
		return CallerSelf{}, FleetSnapshot{}, err
	}
	if all {
		if err := RefuseNonOperatorOverride(self, "--all"); err != nil {
			return CallerSelf{}, FleetSnapshot{}, err
		}
	}
	fleet, err := ReadFleet(ctx, out, services, true)
	return self, fleet, err
}

// ReadFleet reads the fleet from orchd once.
func ReadFleet(ctx context.Context, out *output.Output, services types.DaemonClient, skipBackends bool) (FleetSnapshot, error) {
	if skipBackends {
		skip := true
		return ReadRpc(ctx, out, services, wire.FleetCall(wire.FleetParams{SkipBackends: orchd.Some(skip)}), nil)
	}
	return ReadRpc(ctx, out, services, wire.FleetCall(wire.FleetParams{}), nil)
}
