package handlers

import (
	"context"
	"encoding/json"

	"fmt"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordAbortedTurn ends the turn of an agent orchd aborted through a channel nothing reports from.
func recordAbortedTurn(ctx context.Context, state *server.DaemonState, agentID types.AgentId) error {
	key := agentID
	status, err := dbOf(state).SelectAgentStatus(ctx, key)
	if err != nil {
		return err
	}
	if status == nil || !agentstate.IsTurnState(orchd.AgentState(status.State)) {
		return nil
	}
	finishedAt := types.Millis(state.Clock())
	_, err = server.AcceptStatusReport(ctx, state, state.Directory, dbOf(state), state.Control, string(key), orchd.StatusPatch{State: orchd.AgentStateAborted, FinishedAt: orchd.PatchSet(finishedAt)}, func(event orchd.NotifyEvent) {
		server.PublishFromOrchd(state, types.NotifyEvent(event))
	}, state.Clock().UnixMilli())
	return err
}

// abortHere cancels the current turn of an agent this orchd runs through the control dispatcher.
func abortHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (wire.AbortResult, error) {
	outcome, err := deliverAgentControl(ctx, state, agent, types.ControlAbort{})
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
			if err := recordAbortedTurn(ctx, state, agent.ID); err != nil {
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
	return atAgentHost(ctx, state, key, agentHostActs[wire.AbortResult]{
		Here: func(ctx context.Context, agent types.HereAgent) (wire.AbortResult, error) {
			return abortHere(ctx, state, agent)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AbortResult, error) {
			request, err := orchd.NewPeerDriveAbort(orchd.PeerDriveAbort{Action: orchd.PeerDriveAbortActionAbort, Key: key, Actor: orchd.NonEmpty(params.Actor)})
			if err != nil {
				return wire.AbortResult{}, err
			}
			answer, err := driveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return wire.AbortResult{}, err
			}
			abort, err := orchd.ExpectPeerDriveResult[orchd.PeerDriveResultAbort](answer)
			if err != nil {
				return wire.AbortResult{}, err
			}
			return abort.Aborted, nil
		},
	})
}

// releaseWorktree removes a closed agent's worktree when it holds no work. A failure keeps the
// worktree and is logged: the close itself stands.
func releaseWorktree(ctx context.Context, state *server.DaemonState, agent types.HereAgent) {
	settings, err := server.AgentSettings(ctx, state, agent.ID)
	if err == nil {
		var outcome string
		outcome, err = removeEmptyWorktreeHere(ctx, dbOf(state), settings.Worktrees, agent, run.Exec)
		if err == nil && outcome != "none" {
			state.Services.Logger.ForAgent(agent.ID).Info("close.worktree", orchlog.Text("outcome", outcome))
		}
	}
	if err != nil {
		state.Services.Logger.ForAgent(agent.ID).Warn("close.worktree-failed", orchlog.Text("message", err.Error()))
	}
}

// closeHere ends an agent this orchd runs: signal its process and close its pane, then record the
// ending here. One already ended is a no-op, as a close is.
func closeHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, actor string) (types.SignalOutcome, error) {
	wireTarget, err := entities.CloseTargetOfAgent(ctx, state.Here, state.Backends, dbOf(state), state.Presence, agent, func(address string, backendID orchd.Optional[string]) {
		state.Services.Logger.Warn("close.unknown-backend", orchlog.TextOrNull("backend", backendID), orchlog.Text("handle", address))
	})
	if err != nil {
		return "", err
	}
	if wireTarget == nil {
		return types.SignalOutcomeGone, nil
	}
	record := wire.AgentClosedParams{Key: string(agent.ID), Actor: actor}
	// An agent that is one session on a process other agents share ends with its session: the
	// process is not its own to signal.
	if state.Sessions.SharesProcess(string(agent.ID)) {
		if err := recordClose(ctx, state, agent, record); err != nil {
			return "", err
		}
		return types.SignalOutcomeSignalled, nil
	}
	signalled, err := signalClose(ctx, state, *wireTarget)
	if err != nil {
		return "", err
	}
	if err := recordClose(ctx, state, agent, record); err != nil {
		return "", err
	}
	if signalled {
		return types.SignalOutcomeSignalled, nil
	}
	return types.SignalOutcomeGone, nil
}

// signalClose signals an agent's process and closes its pane, reporting whether anything was
// signalled or closed by its backend.
func signalClose(ctx context.Context, state *server.DaemonState, wireTarget orchd.CloseTarget) (bool, error) {
	target, err := links.CloseTargetOf(state.Here, state.Backends, wireTarget)
	if err != nil {
		return false, err
	}
	current, err := state.Services.Settings.Current()
	if err != nil {
		return false, err
	}
	timing := links.ExitTiming{ExitPollMs: current.Timeouts.ExitPollMS, CloseExitMs: current.Timeouts.CloseExitMS}
	attempt, err := links.AttemptClose(ctx, target, timing)
	if err != nil {
		return false, err
	}
	if attempt.Failure != "" {
		return false, fmt.Errorf("%s", attempt.Failure)
	}
	return attempt.Signalled || attempt.ClosedByBackend, nil
}

// recordClose ends the agent's held session in the background, records the ending, and releases its
// worktree when it holds no work.
func recordClose(ctx context.Context, state *server.DaemonState, agent types.HereAgent, record wire.AgentClosedParams) error {
	sessionCtx := context.WithoutCancel(ctx)
	go func() {
		if err := state.Sessions.End(sessionCtx, string(agent.ID)); err != nil {
			state.Services.Logger.ForAgent(agent.ID).Warn("held-session.end-failed", orchlog.Text("message", err.Error()))
		}
	}()
	if err := closeAgent(ctx, state, record); err != nil {
		return err
	}
	releaseWorktree(ctx, state, agent)
	return nil
}

// CloseAnywhere answers `agent-closed`: end an agent where it runs and record the ending. One on a
// linked host is ended by that host's orchd first, over the link; this host then records it. Never
// gated.
func CloseAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentClosedParams) (wire.AgentClosedResult, error) {
	return atAgentHost(ctx, state, params.Key, agentHostActs[wire.AgentClosedResult]{
		Here: func(ctx context.Context, agent types.HereAgent) (wire.AgentClosedResult, error) {
			outcome, err := closeHere(ctx, state, agent, params.Actor)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			return wire.AgentClosedResult{Outcome: orchd.SignalOutcome(outcome)}, nil
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AgentClosedResult, error) {
			request, err := orchd.NewPeerDriveClose(orchd.PeerDriveClose{Action: orchd.PeerDriveCloseActionClose, Key: params.Key, Actor: orchd.NonEmpty(params.Actor)})
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			answer, err := driveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			closed, err := orchd.ExpectPeerDriveResult[orchd.PeerDriveResultClose](answer)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			if err := closeAgent(ctx, state, params); err != nil {
				return wire.AgentClosedResult{}, err
			}
			return wire.AgentClosedResult{Outcome: closed.Outcome}, nil
		},
	})
}

// peerDriveHead is the key and the actor every peer-drive variant carries.
type peerDriveHead struct {
	Key   string `json:"key"`
	Actor string `json:"actor"`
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

// placeAndDrive places the agent of key here, then drives it with act for the variant it is given.
func placeAndDrive[V any](ctx context.Context, state *server.DaemonState, key string, variant V, actor string, act func(context.Context, *server.DaemonState, V, types.HereAgent, string) (wire.PeerDriveResult, error)) (wire.PeerDriveResult, error) {
	agent, err := processplace.PlaceHere(ctx, state.Here, dbOf(state), key)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return act(ctx, state, variant, agent, actor)
}

// PeerDrive answers `peer-drive`: a linked host's orchd drives an agent it asked this host to run,
// through the same code this orchd drives its own agents with.
func PeerDrive(ctx context.Context, state *server.DaemonState, params wire.PeerDriveParams, request types.RpcRequestContext) (wire.PeerDriveResult, error) {
	head, kind, err := peerDriveHeadOf(params)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	peer, err := requireOriginPeer(ctx, dbOf(state), request, types.AgentId(head.Key))
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	key, actor := head.Key, head.Actor
	state.Services.Logger.ForAgent(types.AgentId(key)).Info("peer.drive", orchlog.Text("peer", string(peer)), orchlog.Text("action", string(kind)), orchlog.TextOrNull("actor", orchd.NonEmpty(actor)))
	variant, err := params.Variant()
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return drivePeerVariant(ctx, state, variant, key, actor, kind)
}

// drivePeerVariant runs one peer drive on the agent key, through the same code this orchd drives its own agents with.
func drivePeerVariant(ctx context.Context, state *server.DaemonState, variant orchd.PeerDriveVariant, key string, actor string, kind orchd.PeerDriveKind) (wire.PeerDriveResult, error) {
	switch v := variant.(type) {
	case orchd.PeerDriveReap:
		return reapPeerAgent(ctx, state, key)
	case orchd.PeerDriveDispatch:
		return placeAndDrive(ctx, state, key, v, actor, driveDispatchHere)
	case orchd.PeerDriveMessage:
		return placeAndDrive(ctx, state, key, v, actor, driveMessageHere)
	case orchd.PeerDriveModel:
		return placeAndDrive(ctx, state, key, v, actor, driveModelHere)
	case orchd.PeerDriveLifecycle:
		return placeAndDrive(ctx, state, key, v, actor, driveLifecycleHere)
	case orchd.PeerDriveClear:
		return placeAndDrive(ctx, state, key, v, actor, driveClearHere)
	case orchd.PeerDriveRename:
		return placeAndDrive(ctx, state, key, v, actor, driveRenameHere)
	case orchd.PeerDriveAbort:
		return placeAndDrive(ctx, state, key, v, actor, driveAbortHere)
	case orchd.PeerDriveClose:
		return placeAndDrive(ctx, state, key, v, actor, driveCloseHere)
	case orchd.PeerDrivePane:
		return placeAndDrive(ctx, state, key, v, actor, drivePaneHere)
	case orchd.PeerDriveWait:
		return placeAndDrive(ctx, state, key, v, actor, driveWaitHere)
	}
	return wire.PeerDriveResult{}, fmt.Errorf("unknown peer drive %s", kind)
}

// reapPeerAgent reaps the agent key for the peer that asked this host to run it.
func reapPeerAgent(ctx context.Context, state *server.DaemonState, key string) (wire.PeerDriveResult, error) {
	reaped, err := reapForPeer(ctx, state.Liveness, dbOf(state), state.Control, key)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultReap(orchd.PeerDriveResultReap{Action: orchd.PeerDriveResultReapActionReap, Reaped: reaped})
}

// driveDispatchHere dispatches a peer's text, or its worker's text, to an agent placed here.
func driveDispatchHere(ctx context.Context, state *server.DaemonState, variant orchd.PeerDriveDispatch, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	key := agent.ID
	text := variant.Text
	if variant.Worker != nil {
		projectSettings, err := server.AgentProjectSettings(ctx, state, key)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		text, err = server.WorkerText(ctx, state, key, projectSettings, variant.Text, *variant.Worker, types.WorkerHeaderContext{}, nil)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
	}
	accepted, err := confirmTextWrite(ctx, state, agent, types.DispatchPayload{Text: text}, func(context.Context, types.CorrelationId) error { return nil })
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultDispatch(orchd.PeerDriveResultDispatch{Action: orchd.PeerDriveResultDispatchActionDispatch, Accepted: orchd.PeerDriveResultDispatchAccepted(accepted.Accepted), Ack: accepted.Ack, Id: accepted.Id})
}

// driveMessageHere sends a peer's message to an agent placed here.
func driveMessageHere(ctx context.Context, state *server.DaemonState, variant orchd.PeerDriveMessage, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	sent, err := messageHere(ctx, state, agent, messageBody{from: variant.From, sender: variant.Sender, Text: variant.Text}, variant.Down, types.QuestionId(variant.QuestionId.Value))
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultMessage(orchd.PeerDriveResultMessage{Action: orchd.PeerDriveResultMessageActionMessage, Accepted: orchd.PeerDriveResultMessageAccepted(sent.Accepted), Ack: sent.Ack, Answered: sent.Answered, Id: sent.Id})
}

// driveModelHere switches the model of an agent placed here.
func driveModelHere(ctx context.Context, state *server.DaemonState, variant orchd.PeerDriveModel, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	applied, err := applyModel(ctx, state, agent, variant.Model)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultModel(orchd.PeerDriveResultModel{Action: orchd.PeerDriveResultModelActionModel, Applied: applied.Applied, Ok: orchd.PeerDriveResultModelOk(applied.Ok)})
}

// driveLifecycleHere runs a peer's lifecycle request on an agent placed here.
func driveLifecycleHere(ctx context.Context, state *server.DaemonState, variant orchd.PeerDriveLifecycle, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	done, err := lifecycleHere(ctx, state, agent, variant.Request)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultLifecycle(orchd.PeerDriveResultLifecycle{Action: orchd.PeerDriveResultLifecycleActionLifecycle, Bridge: done.Bridge, Command: done.Command, Form: done.Form, Ok: done.Ok, Reason: done.Reason, Relaunched: done.Relaunched})
}

// driveClearHere clears the conversation of an agent placed here.
func driveClearHere(ctx context.Context, state *server.DaemonState, _ orchd.PeerDriveClear, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	cleared, err := clearHere(ctx, state, agent)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultClear(orchd.PeerDriveResultClear{Action: orchd.PeerDriveResultClearActionClear, Ok: orchd.PeerDriveResultClearOk(cleared.Ok)})
}

// driveRenameHere renames an agent placed here.
func driveRenameHere(ctx context.Context, state *server.DaemonState, variant orchd.PeerDriveRename, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	renamed, err := renameHere(ctx, state, agent, variant.Name)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultRename(orchd.PeerDriveResultRename{Action: orchd.PeerDriveResultRenameActionRename, Chrome: renamed.Chrome, ChromeError: renamed.ChromeError})
}

// driveAbortHere aborts the turn of an agent placed here.
func driveAbortHere(ctx context.Context, state *server.DaemonState, _ orchd.PeerDriveAbort, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	aborted, err := abortHere(ctx, state, agent)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultAbort(orchd.PeerDriveResultAbort{Action: orchd.PeerDriveResultAbortActionAbort, Aborted: aborted})
}

// driveCloseHere closes an agent placed here.
func driveCloseHere(ctx context.Context, state *server.DaemonState, _ orchd.PeerDriveClose, agent types.HereAgent, actor string) (wire.PeerDriveResult, error) {
	outcome, err := closeHere(ctx, state, agent, actor)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultClose(orchd.PeerDriveResultClose{Action: orchd.PeerDriveResultCloseActionClose, Outcome: orchd.SignalOutcome(outcome)})
}

// drivePaneHere acts on the pane of an agent placed here.
func drivePaneHere(ctx context.Context, state *server.DaemonState, variant orchd.PeerDrivePane, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	outcome, err := PaneHere(ctx, state, agent, variant.Pane)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultPane(orchd.PeerDriveResultPane{Action: orchd.PeerDriveResultPaneActionPane, Outcome: outcome})
}

// driveWaitHere waits for an agent placed here to reach a state.
func driveWaitHere(ctx context.Context, state *server.DaemonState, variant orchd.PeerDriveWait, agent types.HereAgent, _ string) (wire.PeerDriveResult, error) {
	waited, err := waitHere(ctx, state, string(agent.ID), variant.Until, variant.TimeoutMs)
	if err != nil {
		return wire.PeerDriveResult{}, err
	}
	return orchd.NewPeerDriveResultWait(orchd.PeerDriveResultWait{Action: orchd.PeerDriveResultWaitActionWait, Reached: waited.Reached, State: waited.State})
}
