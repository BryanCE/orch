package handlers

import (
	"context"

	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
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
	if status == nil || !agentstate.IsTurnState(string(status.State)) {
		return nil
	}
	finishedAt := float64(time.Now().UnixMilli())
	_, err = server.AcceptStatusReport(ctx, state.Directory, dbOf(state), key, orchd.StatusPatch{State: ptrOf(orchd.AgentStateAborted), FinishedAt: &finishedAt}, func(event orchd.NotifyEvent) {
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
	outcome, err := dispatch.DeliverControl(ctx, state.Directory, dbOf(state), state.PackageRoot(), settings, state.Services.Models, agent, types.ControlAbort{}, time.Now, run.Exec)
	if err != nil {
		return wire.AbortResult{}, err
	}
	switch o := outcome.(type) {
	case types.ControlBoundaryAnswerOutcome:
		if o.Reason != "no-pane" && o.Reason != "no-environment-role" {
			return wire.AbortResult{}, fmt.Errorf("%s", o.Text)
		}
		var answer wire.AbortResult
		if err := answer.FromAborted1(orchd.AbortedAnswer{Outcome: orchd.Aborted1OutcomeAnswer, Reason: orchd.PaneAnswerReason(o.Reason), Text: o.Text}); err != nil {
			return wire.AbortResult{}, err
		}
		return answer, nil
	case types.ControlBoundaryInvokeOutcome:
		if o.Ack == types.ControlAckNone {
			if err := recordAbortedTurn(ctx, state, string(agent.ID)); err != nil {
				return wire.AbortResult{}, err
			}
		}
		var aborted wire.AbortResult
		if err := aborted.FromAborted0(orchd.AbortedAborted{Outcome: orchd.Aborted0OutcomeAborted}); err != nil {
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
	return AtAgentHost(ctx, state, key, AgentHostActs[wire.AbortResult]{
		Here: func(ctx context.Context, agent types.HereAgent) (wire.AbortResult, error) {
			return abortHere(ctx, state, agent)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AbortResult, error) {
			var request orchd.PeerDrive
			if err := request.FromPeerDrive6(orchd.PeerDriveAbort{Action: orchd.PeerDrive6ActionAbort, Key: key, Actor: params.Actor}); err != nil {
				return wire.AbortResult{}, err
			}
			answer, err := DriveOnHost(ctx, state, hostLink, request)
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
		outcome, err = RemoveEmptyWorktreeHere(ctx, dbOf(state), settings.Worktrees, agent, run.Exec)
		if err == nil && outcome != "none" {
			state.Services.Logger.Info("close.worktree", orchlog.Fields(map[string]any{"outcome": outcome}), agentLogContext(string(agent.ID)))
		}
	}
	if err != nil {
		state.Services.Logger.Warn("close.worktree-failed", orchlog.Fields(map[string]any{"message": util.ErrorMessage(err)}), agentLogContext(string(agent.ID)))
	}
}

// closeHere ends an agent this orchd runs: signal its process and close its pane, then record the
// ending here. One already ended is a no-op, as a close is.
func closeHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, actor *string) (types.SignalOutcome, error) {
	wireTarget, err := entities.CloseTargetOfAgent(ctx, dbOf(state), agent, func(address string, backendID *string) {
		state.Services.Logger.Warn("close.unknown-backend", orchlog.Fields(map[string]any{"backend": backendID, "handle": address}), nil)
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
				state.Services.Logger.Warn("held-session.end-failed", orchlog.Fields(map[string]any{"message": util.ErrorMessage(err)}), agentLogContext(string(agent.ID)))
			}
		}()
	}
	// An agent that is one session on a process other agents share ends with its session: the
	// process is not its own to signal.
	if server.SharesProcess(string(agent.ID)) {
		endSession()
		if _, err := CloseAgent(ctx, state, record); err != nil {
			return "", err
		}
		releaseWorktree(ctx, state, agent)
		return types.SignalOutcomeSignalled, nil
	}
	target, err := links.CloseTargetOf(*wireTarget)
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
	if _, err := CloseAgent(ctx, state, record); err != nil {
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
	return AtAgentHost(ctx, state, params.Key, AgentHostActs[wire.AgentClosedResult]{
		Here: func(ctx context.Context, agent types.HereAgent) (wire.AgentClosedResult, error) {
			outcome, err := closeHere(ctx, state, agent, params.Actor)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			return wire.AgentClosedResult{Outcome: orchd.SignalOutcome(outcome)}, nil
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.AgentClosedResult, error) {
			var request orchd.PeerDrive
			if err := request.FromPeerDrive7(orchd.PeerDriveClose{Action: orchd.PeerDrive7ActionClose, Key: params.Key, Actor: params.Actor}); err != nil {
				return wire.AgentClosedResult{}, err
			}
			answer, err := DriveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			closed, err := answer.AsClose()
			if err != nil {
				return wire.AgentClosedResult{}, err
			}
			if _, err := CloseAgent(ctx, state, params); err != nil {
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

// peerDriveHeadOf is a peer drive's agent and actor, and the kind of drive it asks for.
func peerDriveHeadOf(params wire.PeerDriveParams) (peerDriveHead, orchd.PeerDriveKind, error) {
	head, err := orchjson.Reshape[peerDriveHead](params)
	if err != nil {
		return peerDriveHead{}, "", err
	}
	kind, err := params.Kind()
	return head, kind, err
}

// peerDriveAnswer makes one variant of a peer-drive answer: pack sets the variant the answer holds.
func peerDriveAnswer(pack func(answer *wire.PeerDriveResult) error) (wire.PeerDriveResult, error) {
	var answer wire.PeerDriveResult
	if err := pack(&answer); err != nil {
		return wire.PeerDriveResult{}, err
	}
	return answer, nil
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
	state.Services.Logger.Info("peer.drive", orchlog.Fields(map[string]any{"peer": peer, "action": string(kind), "actor": actor}), agentLogContext(key))
	if kind == orchd.PeerDriveKindReap {
		reaped, err := ReapForPeer(ctx, dbOf(state), key)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult8(orchd.PeerDriveResultReap{Action: orchd.PeerDriveResult8ActionReap, Reaped: reaped})
		})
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
		accepted, err := ConfirmTextWrite(ctx, state, agent, TextPayload{Action: "dispatch", Text: text}, func(string) error { return nil })
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult0(orchd.PeerDriveResultDispatch{Action: orchd.PeerDriveResult0ActionDispatch, Accepted: orchd.PeerDriveResult0Accepted(accepted.Accepted), Ack: accepted.Ack, Id: accepted.Id})
		})
	case orchd.PeerDriveKindMessage:
		variant, err := params.AsMessage()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		sent, err := MessageHere(ctx, state, agent, MessageBody{From: variant.From, Sender: variant.Sender, Text: variant.Text}, variant.Down, variant.QuestionId)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult1(orchd.PeerDriveResultMessage{Action: orchd.PeerDriveResult1ActionMessage, Accepted: orchd.PeerDriveResult1Accepted(sent.Accepted), Ack: sent.Ack, Answered: sent.Answered, Id: sent.Id})
		})
	case orchd.PeerDriveKindModel:
		variant, err := params.AsModel()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		applied, err := ApplyModel(ctx, state, agent, variant.Model)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult2(orchd.PeerDriveResultModel{Action: orchd.PeerDriveResult2ActionModel, Applied: applied.Applied, Ok: orchd.PeerDriveResult2Ok(applied.Ok)})
		})
	case orchd.PeerDriveKindLifecycle:
		variant, err := params.AsLifecycle()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		done, err := LifecycleHere(ctx, state, agent, variant.Request)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult3(orchd.PeerDriveResultLifecycle{Action: orchd.PeerDriveResult3ActionLifecycle, Bridge: done.Bridge, Command: done.Command, Form: done.Form, Ok: done.Ok, Reason: done.Reason, Relaunched: done.Relaunched})
		})
	case orchd.PeerDriveKindClear:
		cleared, err := ClearHere(ctx, state, agent)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult4(orchd.PeerDriveResultClear{Action: orchd.PeerDriveResult4ActionClear, Ok: orchd.PeerDriveResult4Ok(cleared.Ok)})
		})
	case orchd.PeerDriveKindRename:
		variant, err := params.AsRename()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		renamed, err := RenameHere(ctx, state, agent, variant.Name)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult5(orchd.PeerDriveResultRename{Action: orchd.PeerDriveResult5ActionRename, Chrome: renamed.Chrome, ChromeError: renamed.ChromeError})
		})
	case orchd.PeerDriveKindAbort:
		aborted, err := abortHere(ctx, state, agent)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult6(orchd.PeerDriveResultAbort{Action: orchd.PeerDriveResult6ActionAbort, Aborted: aborted})
		})
	case orchd.PeerDriveKindClose:
		outcome, err := closeHere(ctx, state, agent, actor)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult7(orchd.PeerDriveResultClose{Action: orchd.PeerDriveResult7ActionClose, Outcome: orchd.SignalOutcome(outcome)})
		})
	case orchd.PeerDriveKindPane:
		variant, err := params.AsPane()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		outcome, err := PaneHere(ctx, state, agent, variant.Pane)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult9(orchd.PeerDriveResultPane{Action: orchd.PeerDriveResult9ActionPane, Outcome: outcome})
		})
	case orchd.PeerDriveKindWait:
		variant, err := params.AsWait()
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		waited, err := WaitHere(ctx, state, string(agent.ID), variant.Until, variant.TimeoutMs)
		if err != nil {
			return wire.PeerDriveResult{}, err
		}
		return peerDriveAnswer(func(answer *wire.PeerDriveResult) error {
			return answer.FromPeerDriveResult10(orchd.PeerDriveResultWait{Action: orchd.PeerDriveResult10ActionWait, Reached: waited.Reached, State: waited.State})
		})
	default:
		return wire.PeerDriveResult{}, fmt.Errorf("unknown peer drive %s", kind)
	}
}
