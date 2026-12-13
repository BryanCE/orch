package server

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const restartDelay = 10 * time.Millisecond

// EndHeldAgents ends every live agent whose PTY this orchd holds, with why orchd is going as its reason,
// and publishes its ending. Called before the PTYs go, so the events name live agents.
func EndHeldAgents(ctx context.Context, state *DaemonState, why string, now func() time.Time) error {
	host, err := hosts.HostIdentity()
	if err != nil {
		return err
	}
	reason := fmt.Sprintf("orchd on %s %s, which ended the PTY it held", host.Name, why)
	db := state.Store.Get()
	for _, id := range state.Held.Ids() {
		// A login terminal is held too, and is no agent.
		view, err := db.AgentView(ctx, id)
		if err != nil {
			return err
		}
		if view == nil || view.EndedAt != nil {
			continue
		}
		at := now()
		place, err := processplace.PlaceHere(ctx, db, id)
		if err != nil {
			return err
		}
		written, err := presence.RecordAgentStatus(ctx, db, place, types.StatusPatch{
			State: heldEndingStatePointer(orchd.AgentStateExited), LastError: &reason,
		}, at.UnixMilli())
		if err != nil {
			return err
		}
		previous := heldPreviousState(written.Previous)
		eventAt := now()
		event, err := TransitionEventFromRow(ctx, db, written.Current, previous, orchd.TransitionStateExited, eventAt)
		if err != nil {
			return err
		}
		if err := publishHeldEvent(state, event); err != nil {
			return err
		}
		if err := db.EndAgent(ctx, id, at.UnixMilli(), nil); err != nil {
			return err
		}
	}
	return nil
}

func heldPreviousState(previous *orchd.AgentStatusRow) orchd.AgentState {
	if previous != nil && agentstate.IsAgentState(previous.State) {
		return orchd.AgentState(previous.State)
	}
	return orchd.AgentStateUnknown
}

func publishHeldEvent(state *DaemonState, event orchd.NotifyEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	var notification types.NotifyEvent
	if err := json.Unmarshal(data, &notification); err != nil {
		return err
	}
	PublishFromOrchd(state, notification)
	return nil
}

// RestartOrchd hands orchd over to the code installed now: a reload, or the end of orch update.
// The new process holds none of these PTYs, so each agent in one ends, saying why.
func RestartOrchd(state *DaemonState, deps OwnershipDeps) {
	time.AfterFunc(restartDelay, func() {
		if err := EndHeldAgents(context.Background(), state, "restarted", time.Now); err != nil {
			logHeldEndingError(state, err)
			return
		}
		state.Mu.Lock()
		server := state.Server
		state.Mu.Unlock()
		if server == nil {
			return
		}
		if err := server.Close(); err != nil {
			logHeldEndingError(state, err)
			return
		}
		if err := ReexecSelf(state.Directory, deps); err != nil {
			logHeldEndingError(state, err)
		}
	})
}

func logHeldEndingError(state *DaemonState, err error) {
	logger := state.Services.Logger
	if logger == nil {
		return
	}
	encoded, marshalErr := json.Marshal(err.Error())
	if marshalErr != nil {
		return
	}
	logger.Error("daemon.held-ending-failed", map[string]types.LogValue{"error": types.LogValue(encoded)}, nil)
}

func heldEndingStatePointer(state orchd.AgentState) *orchd.AgentState { return &state }
