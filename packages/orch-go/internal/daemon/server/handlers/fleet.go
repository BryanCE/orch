// The fleet as orchd holds it, served whole: a command reads views, presence
// and entities from one answer instead of opening the store.
package handlers

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// FleetSnapshot serves the fleet whole: the agent views, the presence entries and the entities.
func FleetSnapshot(ctx context.Context, state *server.DaemonState, params wire.FleetParams) (wire.FleetResult, error) {
	db := state.Store.Get()
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return wire.FleetResult{}, err
	}
	clock := server.NewPhaseClock(state.Clock)
	views, err := db.AgentViews(ctx)
	if err != nil {
		return wire.FleetResult{}, err
	}
	clock.Lap("views")
	held, err := state.Presence.PresenceList(ctx)
	if err != nil {
		return wire.FleetResult{}, err
	}
	// The response's presence order follows the store's agent order.
	clock.Lap("presence")
	built, err := entities.BuildEntities(ctx, state.Here, db, state.Presence, settings, state.Census, entities.BuildEntitiesOptions{SkipBackends: params.SkipBackends.Set && params.SkipBackends.Value})
	if err != nil {
		return wire.FleetResult{}, err
	}
	sorted := entities.SortEntities(built)
	clock.Lap("entities")
	state.Services.Logger.Trace("fleet.phases", clock.LogFields()...)
	return wire.FleetResult{Views: views, Presence: held, Entities: sorted}, nil
}

// reapedExactKey reports whether target is a reaped agent: it has no presence, only history, and an
// operator may still read it by exact key.
func reapedExactKey(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, credential orchd.Caller, target string) (bool, error) {
	kind, err := authority.CallerKindOf(ctx, thisHost, db, credential)
	if err != nil {
		return false, err
	}
	if kind != orchd.CallerKindOperator {
		return false, nil
	}
	entry, err := book.PresenceEntry(ctx, types.AgentId(target))
	if err != nil || entry != nil {
		return false, err
	}
	one := 1
	runs, err := db.SelectRuns(ctx, target, &one)
	return len(runs) > 0, err
}

// CapacityOf answers the held capacity of the fleet, scoped as the params ask.
func CapacityOf(ctx context.Context, state *server.DaemonState, params wire.CapacityParams) (wire.CapacityResult, error) {
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return wire.CapacityResult{}, err
	}
	held, err := state.Capacity.HeldCapacity(ctx, &settings)
	if err != nil {
		return wire.CapacityResult{}, err
	}
	return policy.ScopeCapacity(held, policy.CapacityScope{
		PackRootID: policy.OptionalString{Present: params.PackRootId != "", Value: orchd.Some(params.PackRootId)},
		PackSpace:  policy.OptionalString{Present: params.PackSpace != "", Value: orchd.Some(params.PackSpace)},
	}), nil
}

// RunsOf lists the dispatch runs of the agent the target names, or of every agent.
func RunsOf(ctx context.Context, state *server.DaemonState, params wire.RunsParams) (wire.RunsResult, error) {
	db := state.Store.Get()
	var agentKey string
	if params.Target != "" {
		reaped, err := reapedExactKey(ctx, state.Here, db, state.Presence, params.Caller, params.Target)
		if err != nil {
			return wire.RunsResult{}, err
		}
		if reaped {
			agentKey = params.Target
		} else {
			settings, err := state.Services.GlobalSettings()
			if err != nil {
				return wire.RunsResult{}, err
			}
			resolved, err := entities.ResolveTargetFor(ctx, state.Here, db, state.Presence, settings, state.Census, params.Caller, params.Target, nil)
			if err != nil {
				return wire.RunsResult{}, err
			}
			key := resolved.Key
			agentKey = key
		}
	}
	var limit *int
	if params.Limit.Set {
		value := int(params.Limit.Value)
		limit = &value
	}
	runs, err := db.SelectRuns(ctx, agentKey, limit)
	return wire.RunsResult{Runs: runs}, err
}

// RunOf reads one dispatch's run, or null when it has none.
func RunOf(ctx context.Context, db *store.Store, params wire.RunParams) (wire.RunResult, error) {
	run, err := db.SelectRun(ctx, types.DispatchId(params.DispatchId))
	return wire.RunResult{Run: run}, err
}

// AgentStatusOf reads the latest status an agent reported, or null when it reported none.
func AgentStatusOf(ctx context.Context, db *store.Store, params wire.AgentStatusParams) (wire.AgentStatusResult, error) {
	status, err := db.SelectAgentStatus(ctx, types.AgentId(params.Target))
	return wire.AgentStatusResult{Status: status}, err
}

// ProcessLive reports whether the process recorded for an agent is alive.
func ProcessLive(ctx context.Context, liveness *processplace.Liveness, db *store.Store, params wire.ProcessLiveParams) (wire.ProcessLiveResult, error) {
	live, err := liveRecordedProcess(ctx, liveness, db, types.AgentId(params.Target))
	return wire.ProcessLiveResult{Live: live}, err
}
