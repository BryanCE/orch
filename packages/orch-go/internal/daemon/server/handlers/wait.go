// Holding a request until something about an agent is true, where the agent runs: this orchd reads
// what its own agents report; an agent on a linked host is waited on by that host's orchd.
package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// reportedState is the state an agent this orchd runs last reported, or nil when it reported none orch knows.
func reportedState(ctx context.Context, state *server.DaemonState, key string) (orchd.Optional[orchd.AgentState], error) {
	row, err := state.Store.Get().SelectAgentStatus(ctx, types.AgentId(key))
	if err != nil || row == nil {
		return orchd.Optional[orchd.AgentState]{}, err
	}
	if !orchd.AgentState(row.State).Valid() {
		return orchd.Optional[orchd.AgentState]{}, nil
	}
	reported := agentstate.ParseAgentState(row.State)
	return orchd.Some(reported), nil
}

// upHolds reports whether the agent came up by the harness's start-up signal, read from its fleet status row.
func upHolds(ctx context.Context, state *server.DaemonState, key string, startup orchd.StartupSignal) (bool, error) {
	signal := shared.StartupSignal(&startup)
	if signal == nil {
		return false, nil
	}
	fleet, err := state.Fleet.Status(ctx, orchd.Optional[string]{})
	if err != nil {
		return false, err
	}
	for _, row := range fleet.Rows {
		if row.Key == key && signal(row) {
			return true, nil
		}
	}
	return false, nil
}

// resultStored reports whether a result of the agent is stored: the run acceptResultReport writes and then wakes this wait on.
func resultStored(ctx context.Context, state *server.DaemonState, key string) (bool, error) {
	entry, err := state.Presence.PresenceEntry(ctx, types.AgentId(key))
	if err != nil {
		return false, err
	}
	return entry != nil && entry.Result.Set, nil
}

// holdsNow reports whether until holds for the agent now.
func holdsNow(ctx context.Context, state *server.DaemonState, key string, until orchd.WaitUntil) (bool, error) {
	kind, err := until.Kind()
	if err != nil {
		return false, err
	}
	switch kind {
	case orchd.WaitUntilKindState:
		want, err := until.AsState()
		if err != nil {
			return false, err
		}
		reported, err := reportedState(ctx, state, key)
		if err != nil {
			return false, err
		}
		return reported.Set && reported.Value == want.Status, nil
	case orchd.WaitUntilKindUp:
		want, err := until.AsUp()
		if err != nil {
			return false, err
		}
		return upHolds(ctx, state, key, want.Startup)
	case orchd.WaitUntilKindResult:
		return resultStored(ctx, state, key)
	case orchd.WaitUntilKindRegistered:
		view, err := state.Store.Get().AgentView(ctx, types.AgentId(key))
		if err != nil {
			return false, err
		}
		return view != nil, nil
	default:
		return false, fmt.Errorf("unknown wait %s", kind)
	}
}

// waitHere holds until `until` holds for an agent this orchd runs, or until `timeoutMs` passes. A
// registered agent is waited on by its row, every other kind by its status.
func waitHere(ctx context.Context, state *server.DaemonState, key string, until orchd.WaitUntil, timeoutMs int64) (wire.AgentWaitResult, error) {
	kind, err := until.Kind()
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	waiters := &state.Waits.Status
	if kind == orchd.WaitUntilKindRegistered {
		waiters = &state.Waits.Agent
	}
	reached, err := waiters.SettledWithin(ctx, []string{key}, time.Duration(timeoutMs)*time.Millisecond, func() (bool, error) {
		return holdsNow(ctx, state, key, until)
	})
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	last, err := reportedState(ctx, state, key)
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	return wire.AgentWaitResult{Reached: reached, State: last}, nil
}

// WaitAnywhere holds on an agent wherever it runs.
func WaitAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentWaitParams) (wire.AgentWaitResult, error) {
	key, until, timeoutMs := params.Target, params.Until, params.TimeoutMs
	kind, err := until.Kind()
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	// A report for a key is accepted with no caller, and its refusal already says whether the agent exists, so this wait tells a caller nothing more.
	// A registered agent may not exist yet, so no host is found for it: this orchd answers.
	if kind == orchd.WaitUntilKindRegistered {
		return waitHere(ctx, state, key, until, timeoutMs)
	}
	mayResolve, err := entities.CallerMayResolveFor(ctx, state.Store.Get(), params.Caller, orchd.Entity{Key: key})
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	if !mayResolve {
		return wire.AgentWaitResult{}, entities.RefuseForeignTarget(key)
	}
	return atAgentHost(ctx, state, key, agentHostActs[wire.AgentWaitResult]{
		Here: func(ctx context.Context, _ types.HereAgent) (wire.AgentWaitResult, error) {
			return waitHere(ctx, state, key, until, timeoutMs)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AgentWaitResult, error) {
			request, err := orchd.NewPeerDriveWait(orchd.PeerDriveWait{Action: orchd.PeerDriveWaitActionWait, Key: key, Until: until, TimeoutMs: timeoutMs})
			if err != nil {
				return wire.AgentWaitResult{}, err
			}
			answer, err := driveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return wire.AgentWaitResult{}, err
			}
			waited, err := answer.AsWait()
			if err != nil {
				return wire.AgentWaitResult{}, err
			}
			return wire.AgentWaitResult{Reached: waited.Reached, State: waited.State}, nil
		},
	})
}
