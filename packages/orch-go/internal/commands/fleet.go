// The fleet as orchd holds it: one RPC answers views, presence and entities.
// A command reads it once and passes the snapshot down; nothing memoizes it.
package commands

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// FleetSnapshot is the fleet as orchd answers one read of it.
type FleetSnapshot = wire.FleetResult

// ReadFleet reads the fleet from orchd once.
func ReadFleet(ctx context.Context, services types.DaemonClient, skipBackends bool) (FleetSnapshot, error) {
	if skipBackends {
		skip := true
		return ReadRpc[FleetSnapshot](ctx, services, "fleet", wire.FleetParams{SkipBackends: &skip}, nil)
	}
	return ReadRpc[FleetSnapshot](ctx, services, "fleet", nil, nil)
}
