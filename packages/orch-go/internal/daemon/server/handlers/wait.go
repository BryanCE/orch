// Waiting on an agent to report a state, where it runs: this orchd reads the states its own
// agents report; an agent on a linked host is waited on by that host's orchd.
package handlers

import (
	"context"
	"math"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// reportedState is the state an agent this orchd runs last reported, or nil when it reported none orch knows.
func reportedState(ctx context.Context, state *server.DaemonState, key string) (*orchd.AgentState, error) {
	row, err := state.Store.Get().SelectAgentStatus(ctx, key)
	if err != nil || row == nil {
		return nil, err
	}
	if !agentstate.IsAgentState(row.State) {
		return nil, nil
	}
	reported := agentstate.AgentStateFrom(row.State)
	return &reported, nil
}

// WaitHere waits until an agent this orchd runs reports `status`, or until `timeoutMs` passes.
func WaitHere(ctx context.Context, state *server.DaemonState, key string, status orchd.AgentState, timeoutMs int64) (wire.AgentWaitResult, error) {
	current, err := state.Services.Settings.Current()
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	pollMs := current.Timeouts.ResetPollMS
	attempts := int64(math.Max(1, math.Ceil(float64(timeoutMs)/float64(pollMs))))
	reached, err := retry.RetryingAsync("await agent state", func() (bool, error) {
		reported, err := reportedState(ctx, state, key)
		return err == nil && reported != nil && *reported == status, err
	}, types.RetryPolicy{Attempts: attempts, DelayMs: pollMs, Backoff: 1}, retry.Options[bool]{RetryOnResult: func(hit bool) bool { return !hit }})
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	last, err := reportedState(ctx, state, key)
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	return wire.AgentWaitResult{Reached: reached, State: last}, nil
}

// WaitAnywhere waits on an agent wherever it runs.
func WaitAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentWaitParams) (wire.AgentWaitResult, error) {
	key, status, timeoutMs := params.Target, params.Status, params.TimeoutMs
	mayResolve, err := entities.CallerMayResolveFor(ctx, state.Store.Get(), params.Caller, entities.ResolveFor{Key: &key})
	if err != nil {
		return wire.AgentWaitResult{}, err
	}
	if !mayResolve {
		return wire.AgentWaitResult{}, entities.RefuseForeignTarget(key)
	}
	return AtAgentHost(ctx, state, key, AgentHostActs[wire.AgentWaitResult]{
		Here: func(ctx context.Context, _ types.HereAgent) (wire.AgentWaitResult, error) {
			return WaitHere(ctx, state, key, status, timeoutMs)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AgentWaitResult, error) {
			var request orchd.PeerDrive
			if err := request.FromPeerDrive10(orchd.PeerDrive10{Action: orchd.PeerDrive10ActionWait, Key: key, Status: status, TimeoutMs: timeoutMs, Actor: nil}); err != nil {
				return wire.AgentWaitResult{}, err
			}
			answer, err := DriveOnHost(ctx, state, hostLink, request)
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
