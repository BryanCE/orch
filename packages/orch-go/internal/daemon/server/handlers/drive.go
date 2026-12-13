package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// recordAbortedTurn ends the turn of an agent orchd aborted through a channel nothing reports from.
func recordAbortedTurn(ctx context.Context, state *server.DaemonState, key string) error {
	status, err := dbOf(state).SelectAgentStatus(ctx, key)
	if err != nil {
		return err
	}
	if status == nil || !agentstate.IsTurnState(string(status.State)) {
		return nil
	}
	finishedAt := float64(time.Now().UnixMilli())
	return server.AcceptStatusReport(ctx, dbOf(state), key, orchd.StatusPatch{State: ptrOf(orchd.AgentStateAborted), FinishedAt: &finishedAt}, func(event types.NotifyEvent) {
		server.PublishFromOrchd(state, event)
	})
}

// abortHere cancels the current turn of an agent this orchd runs through the control dispatcher.
func abortHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (wire.AbortResult, error) {
	settings, err := server.AgentSettings(ctx, state, string(agent.ID))
	if err != nil {
		return wire.AbortResult{}, err
	}
	outcome, err := dispatch.DeliverControl(ctx, dbOf(state), settings, state.Services.Models, agent, types.ControlAbort{})
	if err != nil {
		return wire.AbortResult{}, err
	}
	switch o := outcome.(type) {
	case types.ControlBoundaryAnswerOutcome:
		if o.Reason != "no-pane" && o.Reason != "no-environment-role" {
			return wire.AbortResult{}, fmt.Errorf("%s", o.Text)
		}
		reason := o.Reason
		text := o.Text
		return wire.AbortResult{Outcome: "answer", Reason: &reason, Text: &text}, nil
	case types.ControlBoundaryInvokeOutcome:
		if o.Ack == types.ControlAckNone {
			if err := recordAbortedTurn(ctx, state, string(agent.ID)); err != nil {
				return wire.AbortResult{}, err
			}
		}
		return wire.AbortResult{Outcome: "aborted"}, nil
	default:
		return wire.AbortResult{}, fmt.Errorf("unknown control outcome %v", outcome)
	}
}

// AbortAnywhere answers `abort`: cancel an agent's turn where it runs. Never gated by a lease.
func AbortAnywhere(ctx context.Context, state *server.DaemonState, params wire.AbortParams) (wire.AbortResult, error) {
	key := params.Target
	return AtAgentHost(ctx, state, key, HostBranches[wire.AbortResult]{
		Here: func(agent types.HereAgent) (wire.AbortResult, error) {
			return abortHere(ctx, state, agent)
		},
		There: func(link types.LinkedHost, _ orchd.HostIdentity) (wire.AbortResult, error) {
			driven, err := DriveOnHost(ctx, state, link, orchd.PeerDrive{Action: "abort", Key: key, Actor: params.Actor})
			if err != nil {
				return wire.AbortResult{}, err
			}
			return *driven.Aborted, nil
		},
	})
}

// releaseWorktree removes a closed agent's worktree when it holds no work. A failure keeps the
// worktree and is logged: the close itself stands.
func releaseWorktree(ctx context.Context, state *server.DaemonState, agent types.HereAgent) {
	settings, err := server.AgentSettings(ctx, state, string(agent.ID))
	if err == nil {
		var outcome string
		outcome, err = RemoveEmptyWorktreeHere(ctx, dbOf(state), settings.Worktrees, agent)
		if err == nil && outcome != "none" {
			state.Services.Logger.Info("close.worktree", logFields(map[string]any{"outcome": outcome}), agentLogContext(string(agent.ID)))
		}
	}
	if err != nil {
		state.Services.Logger.Warn("close.worktree-failed", logFields(map[string]any{"message": util.ErrorMessage(err)}), agentLogContext(string(agent.ID)))
	}
}

// closeHere ends an agent this orchd runs: signal its process and close its pane, then record the
// ending here. One already ended is a no-op, as a close is.
func closeHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, actor *string) (types.SignalOutcome, error) {
	wireTarget, err := entities.CloseTargetOfAgent(ctx, dbOf(state), agent, func(address, backendID string) {
		state.Services.Logger.Warn("close.unknown-backend", logFields(map[string]any{"backend": backendID, "handle": address}), nil)
	})
	if err != nil {
		return "", err
	}
	if wireTarget == nil {
		return types.SignalOutcomeGone, nil
	}
	record := wire.AgentClosedParams{Key: string(agent.ID), Actor: actor}
	endSession := func() {
		go func() {
			if err := server.EndSessionAgent(ctx, state, string(agent.ID)); err != nil {
				state.Services.Logger.Warn("held-session.end-failed", logFields(map[string]any{"message": util.ErrorMessage(err)}), agentLogContext(string(agent.ID)))
			}
		}()
	}
	// An agent that is one session on a process other agents share ends with its session: the
	// process is not its own to signal.
	if server.SharesProcess(string(agent.ID)) {
		endSession()
		if err := CloseAgent(ctx, state, record); err != nil {
			return "", err
		}
		releaseWorktree(ctx, state, agent)
		return types.SignalOutcomeSignalled, nil
	}
	attempt := links.AttemptClose(links.CloseTargetOf(*wireTarget))
	if attempt.Failure != nil {
		return "", fmt.Errorf("%s", *attempt.Failure)
	}
	endSession()
	if err := CloseAgent(ctx, state, record); err != nil {
		return "", err
	}
	releaseWorktree(ctx, state, agent)
	if attempt.Signalled || attempt.ClosedByBackend {
		return types.SignalOutcomeSignalled, nil
	}
	return types.SignalOutcomeGone, nil
}

// CloseAnywhere answers `agent-closed`: end an agent where it runs and record the ending. One on a
// linked host is ended by that host's orchd first, over the link; this host then records it. Never
// gated.
func CloseAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentClosedParams) (wire.AgentClosedResult, error) {
	return AtAgentHost(ctx, state, params.Key, HostBranches[wire.AgentClosedResult]{
		Here: func(agent types.HereAgent) (wire.AgentClosedResult, error) {
			outcome, err := closeHere(ctx, state, agent, params.Actor)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			return wire.AgentClosedResult{Outcome: outcome}, nil
		},
		There: func(link types.LinkedHost, _ orchd.HostIdentity) (wire.AgentClosedResult, error) {
			driven, err := DriveOnHost(ctx, state, link, orchd.PeerDrive{Action: "close", Key: params.Key, Actor: params.Actor})
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			if err := CloseAgent(ctx, state, params); err != nil {
				return wire.AgentClosedResult{}, err
			}
			return wire.AgentClosedResult{Outcome: *driven.Outcome}, nil
		},
	})
}

// PeerDrive answers `peer-drive`: a linked host's orchd drives an agent it asked this host to run,
// through the same code this orchd drives its own agents with.
func PeerDrive(ctx context.Context, state *server.DaemonState, params wire.PeerDriveParams, request types.RpcRequestContext) (wire.PeerDriveResult, error) {
	peer, err := RequireOriginPeer(ctx, dbOf(state), request, params.Key)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	key, actor := params.Key, params.Actor
	state.Services.Logger.Info("peer.drive", logFields(map[string]any{"peer": peer, "action": params.Action, "actor": actor}), agentLogContext(key))
	if params.Action == "reap" {
		reaped, err := ReapForPeer(ctx, dbOf(state), key)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "reap", Reaped: &reaped}, nil
	}
	agent, err := processplace.PlaceHere(ctx, dbOf(state), key)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	switch params.Action {
	case "dispatch":
		text := params.Text
		if params.Worker != nil {
			projectSettings, err := server.AgentProjectSettings(ctx, state, key)
			if err != nil {
				return wire.PeerDriveResult{}, err
			}
			text, err = server.WorkerText(ctx, state, key, projectSettings, params.Text, *params.Worker)
			if err != nil {
				return wire.PeerDriveResult{}, err
			}
		}
		accepted, err := ConfirmTextWrite(ctx, state, agent, TextPayload{Action: "dispatch", Text: text}, func(string) error { return nil })
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "dispatch", Accepted: &accepted.Accepted, ID: &accepted.ID, Ack: &accepted.Ack}, nil
	case "message":
		sent, err := MessageHere(ctx, state, agent, MessageBody{From: *params.From, Sender: *params.Sender, Text: params.Text}, params.Down != nil && *params.Down, params.QuestionID)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "message", Accepted: &sent.Accepted, ID: &sent.ID, Ack: &sent.Ack, Answered: &sent.Answered}, nil
	case "model":
		applied, err := ApplyModel(ctx, state, agent, *params.Model)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "model", SetModel: &applied}, nil
	case "lifecycle":
		done, err := LifecycleHere(ctx, state, agent, *params.Request)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "lifecycle", Lifecycle: &done}, nil
	case "clear":
		cleared, err := ClearHere(ctx, state, agent)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "clear", Clear: &cleared}, nil
	case "rename":
		renamed, err := RenameHere(ctx, state, agent, *params.Name)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "rename", Rename: &renamed}, nil
	case "abort":
		aborted, err := abortHere(ctx, state, agent)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "abort", Aborted: &aborted}, nil
	case "close":
		outcome, err := closeHere(ctx, state, agent, actor)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "close", Outcome: &outcome}, nil
	case "pane":
		outcome, err := PaneHere(ctx, state, agent, *params.Pane)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "pane", PaneOutcome: &outcome}, nil
	case "wait":
		waited, err := WaitHere(ctx, state, string(agent.ID), *params.Status, *params.TimeoutMs)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return wire.PeerDriveResult{Action: "wait", Wait: &waited}, nil
	default:
		return wire.PeerDriveResult{}, fmt.Errorf("unknown peer drive %s", params.Action)
	}
}
