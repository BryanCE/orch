// The fleet as orchd holds it, served whole: a command reads views, presence
// and entities from one answer instead of opening the store.
package handlers

import (
	"context"
	"encoding/json"
	"sort"
	"time"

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
	settings, err := server.InstallSettings(ctx, state)
	if err != nil {
		return wire.FleetResult{}, err
	}
	clock := server.NewPhaseClock(func() float64 { return float64(time.Now().UnixNano()) / float64(time.Millisecond) })
	views, err := db.AgentViews(ctx)
	if err != nil {
		return wire.FleetResult{}, err
	}
	clock.Lap("views")
	loaded, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return wire.FleetResult{}, err
	}
	keys := make([]string, 0, len(loaded))
	for key := range loaded {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	held := make([]orchd.PresenceEntry, 0, len(keys))
	for _, key := range keys {
		held = append(held, loaded[key])
	}
	clock.Lap("presence")
	built, err := entities.BuildEntities(ctx, state.Directory, db, settings, entities.BuildEntitiesOptions{SkipBackends: params.SkipBackends != nil && *params.SkipBackends})
	if err != nil {
		return wire.FleetResult{}, err
	}
	sorted := entities.SortEntities(built)
	clock.Lap("entities")
	phases := map[string]any{}
	for name, took := range clock.Phases() {
		phases[name] = took
	}
	state.Services.Logger.Trace("fleet.phases", leaseLogFields(phases), nil)
	return wire.FleetResult{Views: views, Presence: held, Entities: sorted}, nil
}

// reapedExactKey reports whether target is a reaped agent: it has no presence, only history, and an
// operator may still read it by exact key.
func reapedExactKey(ctx context.Context, db *store.Store, credential orchd.Caller, target string) (bool, error) {
	kind, err := authority.CallerKindOf(ctx, db, credential)
	if err != nil {
		return false, err
	}
	if kind != types.CallerKindOperator {
		return false, nil
	}
	entry, err := presence.PresenceEntry(ctx, db, target)
	if err != nil || entry != nil {
		return false, err
	}
	one := 1
	runs, err := db.SelectRuns(ctx, &target, &one)
	return len(runs) > 0, err
}

// CapacityOf answers the held capacity of the fleet, scoped as the params ask.
func CapacityOf(ctx context.Context, state *server.DaemonState, params wire.CapacityParams) (wire.CapacityResult, error) {
	settings, err := server.InstallSettings(ctx, state)
	if err != nil {
		return wire.CapacityResult{}, err
	}
	held, err := state.Capacity.HeldCapacity(ctx, &settings)
	if err != nil {
		return wire.CapacityResult{}, err
	}
	scoped := policy.ScopeCapacity(held, policy.CapacityScope{
		PackRootID: policy.OptionalString{Present: params.PackRootID != nil, Value: params.PackRootID},
		PackSpace:  policy.OptionalString{Present: params.PackSpace != nil, Value: params.PackSpace},
	})
	encoded, err := json.Marshal(scoped)
	if err != nil {
		return wire.CapacityResult{}, err
	}
	var result wire.CapacityResult
	err = json.Unmarshal(encoded, &result)
	return result, err
}

// RunsOf lists the dispatch runs of the agent the target names, or of every agent.
func RunsOf(ctx context.Context, state *server.DaemonState, params wire.RunsParams) (wire.RunsResult, error) {
	db := state.Store.Get()
	var agentKey *string
	if params.Target != nil {
		reaped, err := reapedExactKey(ctx, db, params.Caller, *params.Target)
		if err != nil {
			return wire.RunsResult{}, err
		}
		if reaped {
			agentKey = params.Target
		} else {
			settings, err := server.InstallSettings(ctx, state)
			if err != nil {
				return wire.RunsResult{}, err
			}
			resolved, err := entities.ResolveTargetFor(ctx, state.Directory, db, settings, params.Caller, *params.Target, nil)
			if err != nil {
				return wire.RunsResult{}, err
			}
			key := resolved.Key
			agentKey = &key
		}
	}
	var limit *int
	if params.Limit != nil {
		value := int(*params.Limit)
		limit = &value
	}
	runs, err := db.SelectRuns(ctx, agentKey, limit)
	return wire.RunsResult{Runs: runs}, err
}

// RunOf reads one dispatch's run, or null when it has none.
func RunOf(ctx context.Context, db *store.Store, params wire.RunParams) (wire.RunResult, error) {
	run, err := db.SelectRun(ctx, params.DispatchID)
	return wire.RunResult{Run: run}, err
}

// AgentStatusOf reads the latest status an agent reported, or null when it reported none.
func AgentStatusOf(ctx context.Context, db *store.Store, params wire.AgentStatusParams) (wire.AgentStatusResult, error) {
	status, err := db.SelectAgentStatus(ctx, params.Target)
	return wire.AgentStatusResult{Status: status}, err
}

// ProcessLive reports whether the process recorded for an agent is alive.
func ProcessLive(ctx context.Context, db *store.Store, params wire.ProcessLiveParams) (wire.ProcessLiveResult, error) {
	live, err := liveRecordedProcess(ctx, db, params.Target)
	return wire.ProcessLiveResult{Live: live}, err
}
