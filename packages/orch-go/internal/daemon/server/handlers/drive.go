package handlers

import (
	"context"
	"encoding/json"

	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// recordAbortedTurn ends the turn of an agent orchd aborted through a channel nothing reports from.
func recordAbortedTurn(ctx context.Context, state *server.DaemonState, key string) error {
	status, err := dbOf(state).SelectAgentStatus(ctx, key)
	if err != nil {
		return err
	}
	if status == nil || !agentstate.IsTurnState(orchd.AgentState(status.State)) {
		return nil
	}
	finishedAt := float64(time.Now().UnixMilli())
	_, err = server.AcceptStatusReport(state, ctx, state.Directory, dbOf(state), state.Control, key, orchd.StatusPatch{State: ptrOf(orchd.AgentStateAborted), FinishedAt: orchd.PatchSet(finishedAt)}, func(event orchd.NotifyEvent) {
		server.PublishFromOrchd(state, types.NotifyEvent(event))
	}, time.Now().UnixMilli())
	return err
}

// abortHere cancels the current turn of an agent this orchd runs through the control dispatcher.
func abortHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (wire.AbortResult, error) {
	settings, err := server.AgentSettings(ctx, state, string(agent.ID))
	if err != nil {
		return wire.AbortResult{}, err
	}
	outcome, err := dispatch.DeliverControl(ctx, state.Liveness, state.Backends, state.Directory, dbOf(state), state.Presence, state.Control, state.PackageRoot(), settings, state.Services.Models, agent, types.ControlAbort{}, time.Now, run.Exec)
	if err != nil {
		return wire.AbortResult{}, err
	}
	switch o := outcome.(type) {
	case types.ControlBoundaryAnswerOutcome:
		if o.Reason != "no-pane" && o.Reason != "no-environment-role" {
			return wire.AbortResult{}, fmt.Errorf("%s", o.Text)
		}
		answer, err := orchd.NewAbortedAnswer(orchd.AbortedAnswer{Outcome: orchd.AbortedAnswerOutcomeAnswer, Reason: orchd.PaneAnswerReason(o.Reason), Text: o.Text})
		if err != nil {
			return wire.AbortResult{}, err
		}
		return answer, nil
	case types.ControlBoundaryInvokeOutcome:
		if o.Ack == types.ControlAckNone {
			if err := recordAbortedTurn(ctx, state, string(agent.ID)); err != nil {
				return wire.AbortResult{}, err
			}
		}
		aborted, err := orchd.NewAbortedAborted(orchd.AbortedAborted{Outcome: orchd.AbortedAbortedOutcomeAborted})
		if err != nil {
			return wire.AbortResult{}, err
		}
		return aborted, nil
	default:
		return wire.AbortResult{}, fmt.Errorf("unknown control outcome %v", outcome)
	}
}

// AbortAnywhere answers `abort`: cancel an agent's turn where it runs. Never gated by a lease.
func AbortAnywhere(ctx context.Context, state *server.DaemonState, params wire.AbortParams) (wire.AbortResult, error) {
	key := params.Target
	return AtAgentHost(ctx, state, key, agentHostActs[wire.AbortResult]{
		Here: func(ctx context.Context, agent types.HereAgent) (wire.AbortResult, error) {
			return abortHere(ctx, state, agent)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AbortResult, error) {
			request, err := orchd.NewPeerDriveAbort(orchd.PeerDriveAbort{Action: orchd.PeerDriveAbortActionAbort, Key: key, Actor: params.Actor})
			if err != nil {
				return wire.AbortResult{}, err
			}
			answer, err := driveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return wire.AbortResult{}, err
			}
			driven, err := answer.AsAbort()
			if err != nil {
				return wire.AbortResult{}, err
			}
			return driven.Aborted, nil
		},
	})
}

// releaseWorktree removes a closed agent's worktree when it holds no work. A failure keeps the
// worktree and is logged: the close itself stands.
func releaseWorktree(ctx context.Context, state *server.DaemonState, agent types.HereAgent) {
	settings, err := server.AgentSettings(ctx, state, string(agent.ID))
	if err == nil {
		var outcome string
		outcome, err = removeEmptyWorktreeHere(ctx, dbOf(state), settings.Worktrees, agent, run.Exec)
		if err == nil && outcome != "none" {
			state.Services.Logger.ForAgent(string(agent.ID)).Info("close.worktree", orchlog.Text("outcome", outcome))
		}
	}
	if err != nil {
		state.Services.Logger.ForAgent(string(agent.ID)).Warn("close.worktree-failed", orchlog.Text("message", util.ErrorMessage(err)))
	}
}

// closeHere ends an agent this orchd runs: signal its process and close its pane, then record the
// ending here. One already ended is a no-op, as a close is.
func closeHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, actor *string) (types.SignalOutcome, error) {
	wireTarget, err := entities.CloseTargetOfAgent(ctx, state.Backends, dbOf(state), state.Presence, agent, func(address string, backendID *string) {
		state.Services.Logger.Warn("close.unknown-backend", orchlog.TextOrNull("backend", backendID), orchlog.Text("handle", address))
	})
	if err != nil {
		return "", err
	}
	if wireTarget == nil {
		return types.SignalOutcomeGone, nil
	}
	record := wire.AgentClosedParams{Key: string(agent.ID), Actor: actor}
	endSession := func() {
		sessionCtx := context.WithoutCancel(ctx)
		go func() {
			if err := server.EndSessionAgent(sessionCtx, string(agent.ID)); err != nil {
				state.Services.Logger.ForAgent(string(agent.ID)).Warn("held-session.end-failed", orchlog.Text("message", util.ErrorMessage(err)))
			}
		}()
	}
	// An agent that is one session on a process other agents share ends with its session: the
	// process is not its own to signal.
	if server.SharesProcess(string(agent.ID)) {
		endSession()
		if _, err := closeAgent(ctx, state, record); err != nil {
			return "", err
		}
		releaseWorktree(ctx, state, agent)
		return types.SignalOutcomeSignalled, nil
	}
	target, err := links.CloseTargetOf(state.Backends, *wireTarget)
	if err != nil {
		return "", err
	}
	current, err := state.Services.Settings.Current()
	if err != nil {
		return "", err
	}
	timing := links.ExitTiming{ExitPollMs: current.Timeouts.ExitPollMS, CloseExitMs: current.Timeouts.CloseExitMS}
	attempt, err := links.AttemptClose(ctx, target, timing)
	if err != nil {
		return "", err
	}
	if attempt.Failure != nil {
		return "", fmt.Errorf("%s", *attempt.Failure)
	}
	endSession()
	if _, err := closeAgent(ctx, state, record); err != nil {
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
	return AtAgentHost(ctx, state, params.Key, agentHostActs[wire.AgentClosedResult]{
		Here: func(ctx context.Context, agent types.HereAgent) (wire.AgentClosedResult, error) {
			outcome, err := closeHere(ctx, state, agent, params.Actor)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			return wire.AgentClosedResult{Outcome: orchd.SignalOutcome(outcome)}, nil
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AgentClosedResult, error) {
			request, err := orchd.NewPeerDriveClose(orchd.PeerDriveClose{Action: orchd.PeerDriveCloseActionClose, Key: params.Key, Actor: params.Actor})
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			answer, err := driveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			closed, err := answer.AsClose()
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			if _, err := closeAgent(ctx, state, params); err != nil {
				return wire.AgentClosedResult{}, err
			}
			return wire.AgentClosedResult{Outcome: closed.Outcome}, nil
		},
	})
}

// peerDriveHead is the key and the actor every peer-drive variant carries.
type peerDriveHead struct {
	Key   string  `json:"key"`
	Actor *string `json:"actor"`
}

// peerDriveHeadOf is a peer drive's agent and actor, and the kind of drive it asks for. A peer drive holds
// its variant as JSON text, so the head is read from that text.
func peerDriveHeadOf(params wire.PeerDriveParams) (peerDriveHead, orchd.PeerDriveKind, error) {
	variant, err := params.MarshalJSON()
	if err != nil {
		return peerDriveHead{}, "", err
	}
	var head peerDriveHead
	if err := json.Unmarshal(variant, &head); err != nil {
		return peerDriveHead{}, "", err
	}
	kind, err := params.Kind()
	return head, kind, err
}

// PeerDrive answers `peer-drive`: a linked host's orchd drives an agent it asked this host to run,
// through the same code this orchd drives its own agents with.
func PeerDrive(ctx context.Context, state *server.DaemonState, params wire.PeerDriveParams, request types.RpcRequestContext) (wire.PeerDriveResult, error) {
	head, kind, err := peerDriveHeadOf(params)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	peer, err := RequireOriginPeer(ctx, dbOf(state), request, head.Key)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	key, actor := head.Key, head.Actor
	state.Services.Logger.ForAgent(key).Info("peer.drive", orchlog.Text("peer", string(peer)), orchlog.Text("action", string(kind)), orchlog.TextOrNull("actor", actor))
	if kind == orchd.PeerDriveKindReap {
		reaped, err := reapForPeer(ctx, state.Liveness, dbOf(state), state.Control, key)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultReap(orchd.PeerDriveResultReap{Action: orchd.PeerDriveResultReapActionReap, Reaped: reaped})
	}
	agent, err := processplace.PlaceHere(ctx, dbOf(state), key)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	switch kind {
	case orchd.PeerDriveKindDispatch:
		variant, err := params.AsDispatch()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		text := variant.Text
		if variant.Worker != nil {
			projectSettings, err := server.AgentProjectSettings(ctx, state, key)
			if err != nil {
				return wire.PeerDriveResult{}, err
			}
			text, err = server.WorkerText(os.Getenv, ctx, state, key, projectSettings, variant.Text, *variant.Worker, types.WorkerHeaderContext{}, nil)
			if err != nil {
				return wire.PeerDriveResult{}, err
			}
		}
		accepted, err := confirmTextWrite(ctx, state, agent, types.DispatchPayload{Text: text}, func(context.Context, string) error { return nil })
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultDispatch(orchd.PeerDriveResultDispatch{Action: orchd.PeerDriveResultDispatchActionDispatch, Accepted: orchd.PeerDriveResultDispatchAccepted(accepted.Accepted), Ack: accepted.Ack, Id: accepted.Id})
	case orchd.PeerDriveKindMessage:
		variant, err := params.AsMessage()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		sent, err := messageHere(ctx, state, agent, messageBody{From: variant.From, Sender: variant.Sender, Text: variant.Text}, variant.Down, variant.QuestionId)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultMessage(orchd.PeerDriveResultMessage{Action: orchd.PeerDriveResultMessageActionMessage, Accepted: orchd.PeerDriveResultMessageAccepted(sent.Accepted), Ack: sent.Ack, Answered: sent.Answered, Id: sent.Id})
	case orchd.PeerDriveKindModel:
		variant, err := params.AsModel()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		applied, err := applyModel(ctx, state, agent, variant.Model)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultModel(orchd.PeerDriveResultModel{Action: orchd.PeerDriveResultModelActionModel, Applied: applied.Applied, Ok: orchd.PeerDriveResultModelOk(applied.Ok)})
	case orchd.PeerDriveKindLifecycle:
		variant, err := params.AsLifecycle()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		done, err := lifecycleHere(ctx, state, agent, variant.Request)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultLifecycle(orchd.PeerDriveResultLifecycle{Action: orchd.PeerDriveResultLifecycleActionLifecycle, Bridge: done.Bridge, Command: done.Command, Form: done.Form, Ok: done.Ok, Reason: done.Reason, Relaunched: done.Relaunched})
	case orchd.PeerDriveKindClear:
		cleared, err := clearHere(ctx, state, agent)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultClear(orchd.PeerDriveResultClear{Action: orchd.PeerDriveResultClearActionClear, Ok: orchd.PeerDriveResultClearOk(cleared.Ok)})
	case orchd.PeerDriveKindRename:
		variant, err := params.AsRename()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		renamed, err := renameHere(ctx, state, agent, variant.Name)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultRename(orchd.PeerDriveResultRename{Action: orchd.PeerDriveResultRenameActionRename, Chrome: renamed.Chrome, ChromeError: renamed.ChromeError})
	case orchd.PeerDriveKindAbort:
		aborted, err := abortHere(ctx, state, agent)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultAbort(orchd.PeerDriveResultAbort{Action: orchd.PeerDriveResultAbortActionAbort, Aborted: aborted})
	case orchd.PeerDriveKindClose:
		outcome, err := closeHere(ctx, state, agent, actor)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultClose(orchd.PeerDriveResultClose{Action: orchd.PeerDriveResultCloseActionClose, Outcome: orchd.SignalOutcome(outcome)})
	case orchd.PeerDriveKindPane:
		variant, err := params.AsPane()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		outcome, err := PaneHere(ctx, state, agent, variant.Pane)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultPane(orchd.PeerDriveResultPane{Action: orchd.PeerDriveResultPaneActionPane, Outcome: outcome})
	case orchd.PeerDriveKindWait:
		variant, err := params.AsWait()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		waited, err := waitHere(ctx, state, string(agent.ID), variant.Until, variant.TimeoutMs)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return orchd.NewPeerDriveResultWait(orchd.PeerDriveResultWait{Action: orchd.PeerDriveResultWaitActionWait, Reached: waited.Reached, State: waited.State})
	case orchd.PeerDriveKindReap:
	}
	return wire.PeerDriveResult{}, fmt.Errorf("unknown peer drive %s", kind)
}
