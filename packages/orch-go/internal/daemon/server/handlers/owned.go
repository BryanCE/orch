package handlers

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// OwnedAgents answers the agents a caller holds, by identity key: what `--all` on a drive verb means.
func OwnedAgents(ctx context.Context, state *server.DaemonState, params wire.OwnedAgentsParams) (wire.OwnedAgentsResult, error) {
	db := state.Store.Get()
	views, err := presence.SpawnedRecords(ctx, db)
	if err != nil {
		return wire.OwnedAgentsResult{}, err
	}
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return wire.OwnedAgentsResult{}, err
	}
	all, err := entities.BuildEntities(ctx, state.Here, db, state.Presence, settings, state.Census)
	if err != nil {
		return wire.OwnedAgentsResult{}, err
	}
	keys := []string{}
	for _, entity := range all {
		if entity.Presence == nil || (params.Live && !types.NotDead(entity.Presence)) {
			continue
		}
		var holder orchd.Optional[string]
		if view := shared.ViewForKey(views, entity.Key); view != nil && view.HeldBy != nil {
			holder = orchd.Some(view.HeldBy.OrchId)
		}
		owns, err := authority.CallerOwns(ctx, state.Here, db, params.Caller, types.AgentId(entity.Key), holder)
		if err != nil {
			return wire.OwnedAgentsResult{}, err
		}
		if owns {
			keys = append(keys, entity.Key)
		}
	}
	return wire.OwnedAgentsResult{Keys: keys}, nil
}
