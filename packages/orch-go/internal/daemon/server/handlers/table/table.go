// Package table is the one handler table orchd serves: every RPC method, bound to one daemon state.
// It lives apart from the boot so a test can serve the real daemon in-process.
package table

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	spawnindex "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/tabs"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// Waking is one handler that wakes the work loop once it has run.
func Waking[P, R any](state *server.DaemonState, handler func(ctx context.Context, params P) (R, error)) func(ctx context.Context, params P) (R, error) {
	return func(ctx context.Context, params P) (R, error) {
		result, err := handler(ctx, params)
		state.Wake.Wake()
		return result, err
	}
}

// HarnessReportIgnored reports whether a harness report about `key` is ignored: orchd owns the state of
// an agent whose form it reports itself.
func HarnessReportIgnored(ctx context.Context, db *store.Store, key string) (bool, error) {
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return false, err
	}
	if view == nil || view.Form == nil {
		return false, nil
	}
	return types.FormSessionOwner[types.FormId(*view.Form)] == "orchd", nil
}

// ReceiptID is the id a peer's request is remembered under: one host's ids never meet another's.
func ReceiptID(context types.RpcRequestContext) *string {
	if context.Peer == nil || context.Once == nil {
		return nil
	}
	id := fmt.Sprintf("%s:%s", *context.Peer, *context.Once)
	return &id
}

// reshape reads one value as another shape that carries the same JSON.
func reshape[R any](value any) (R, error) {
	var result R
	encoded, err := json.Marshal(value)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(encoded, &result)
	return result, err
}

// onceResult reads what a request answered under a receipt as the result its method gives.
func onceResult[R any](method string, answer any) (R, error) {
	result, err := reshape[R](answer)
	if err != nil {
		return result, fmt.Errorf("%s: orchd answered a result this orch cannot read: %w", method, err)
	}
	return result, nil
}

// installedRoot is the installed package directory: above this program's real path, else above the
// orch on PATH.
func installedRoot() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	own, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", err
	}
	if root := util.OrchRootAbove(own); root != "" {
		return root, nil
	}
	if bin := util.BinaryPath(os.Getenv, "orch", runtime.GOOS); bin != "" {
		resolved, err := filepath.EvalSymlinks(bin)
		if err != nil {
			return "", err
		}
		if root := util.OrchRootAbove(resolved); root != "" {
			return root, nil
		}
	}
	return util.PackageRoot(own)
}

// installedManifest is the installed package's published name and version.
func installedManifest() (util.PackageManifest, error) {
	root, err := installedRoot()
	if err != nil {
		return util.PackageManifest{}, err
	}
	return util.PackageManifestAt(root)
}

// withDeps binds a handler that takes the daemon state, what a spawn reads from the machine and the
// method's params to the signature the handler table takes.
func withDeps[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, deps spawnindex.Deps, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		root, err := installedRoot()
		if err != nil {
			var zero R
			return zero, err
		}
		process := spawn.Process{Getenv: os.Getenv, Exec: worktrees.RunWorktreeCommand(run.Exec), Runner: run.Exec}
		return handler(ctx, state, spawnindex.Deps{Process: process, Runner: run.Exec, OrchRoot: root}, params)
	}
}

// withRunner binds a handler that takes the daemon state, the method's params and the runner that
// starts its commands.
func withRunner[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, params P, runner run.Runner) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		return handler(ctx, state, params, run.Exec)
	}
}

// withWaiters binds a handler that takes the store, the question waiters and the method's params.
func withWaiters[P, R any](state *server.DaemonState, waiters *server.QuestionWaiters, handler func(ctx context.Context, db *store.Store, waiters *server.QuestionWaiters, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		return handler(ctx, state.Store.Get(), waiters, params)
	}
}

// The shapes the queue and self handlers take their params in, which their package does not export.
type (
	queueTarget = struct {
		Target string `json:"target"`
		By     string `json:"by"`
	}
	queueEdit = struct {
		Target string `json:"target"`
		By     string `json:"by"`
		Text   string `json:"text"`
	}
	queueTakeOn = struct {
		Target string `json:"target"`
		Taker  string `json:"taker"`
	}
	callerParams = struct {
		Caller orchd.Caller `json:"caller"`
	}
)

// withState binds a handler that takes the daemon state and the method's params to the signature the
// handler table takes.
func withState[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		return handler(ctx, state, params)
	}
}

// withStore binds a handler that takes the store and the method's params.
func withStore[P, R any](state *server.DaemonState, handler func(ctx context.Context, db *store.Store, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		return handler(ctx, state.Store.Get(), params)
	}
}

// withGrants binds a handler that takes the store, the install file's grant settings and the method's params.
func withGrants[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		install, err := server.InstallSettings(ctx, state)
		if err != nil {
			var zero R
			return zero, err
		}
		return handler(ctx, state, install.Grants, params)
	}
}

// withContext binds a handler that takes the daemon state, the method's params and the request's context.
func withContext[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, params P, request types.RpcRequestContext) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, request types.RpcRequestContext) (R, error) {
		return handler(ctx, state, params, request)
	}
}

// bare binds a handler of a method without params.
func bare[R any](handler func(ctx context.Context) (R, error)) func(context.Context, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		return handler(ctx)
	}
}

func logFields(fields map[string]any) map[string]types.LogValue {
	encoded := make(map[string]types.LogValue, len(fields))
	for name, value := range fields {
		raw, _ := json.Marshal(value)
		encoded[name] = types.LogValue(raw)
	}
	return encoded
}

// notifyEvent composes the event a hud shows from what a harness reported and what orchd adds to it.
func notifyEvent(params wire.NotifyParams, added map[string]any) (types.BridgeNotifyEvent, error) {
	fields, err := reshape[map[string]any](params)
	if err != nil {
		return types.BridgeNotifyEvent{}, err
	}
	for name, value := range added {
		fields[name] = value
	}
	return reshape[types.BridgeNotifyEvent](fields)
}

// RpcHandlers is the handler of every RPC method, bound to one daemon state.
func RpcHandlers(state *server.DaemonState) (types.RpcHandlers, error) {
	directory := state.Directory
	services := state.Services
	waiters := server.NewQuestionWaiters()
	publish := func(event orchd.NotifyEvent) {
		converted, err := reshape[types.NotifyEvent](event)
		if err != nil {
			services.Logger.Error("notify.publish_failed", logFields(map[string]any{"message": err.Error()}), nil)
			return
		}
		server.PublishFromOrchd(state, converted)
	}
	installGrants := func(ctx context.Context) (types.GrantSettings, error) {
		install, err := server.InstallSettings(ctx, state)
		return install.Grants, err
	}
	activeHud := func(ctx context.Context, id string) types.PaneHud {
		return registry.ActivePaneHud(ctx, state.Store.Get(), &id)
	}

	typed := wire.Handlers{
		DaemonStatus: func(_ context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.DaemonStatusResult, error) {
			state.Mu.Lock()
			defer state.Mu.Unlock()
			running := func(on bool) orchd.Subsystem {
				if on {
					return orchd.Subsystem("running")
				}
				return orchd.Subsystem("stopped")
			}
			result := wire.DaemonStatusResult{
				Pid:       float64(os.Getpid()),
				StartedAt: state.Boot.StartedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
				UptimeSec: float64(int64(time.Since(state.Boot.StartedAt).Milliseconds() / units.MSPerSecond)),
				CodeHash:  state.Boot.CodeHash,
				Socket:    "unknown",
				Held:      state.Held.Count(),
			}
			if state.Server != nil {
				result.Socket = state.Server.Transport()
				result.TcpEndpoint = state.Server.TcpEndpoint()
			}
			result.Subsystems.WorkLoop = running(state.WorkLoopRunning)
			result.Subsystems.LivenessTick = running(state.LivenessTick != nil)
			result.Subsystems.SettingsWatch = running(state.SettingsWatch != nil)
			return result, nil
		},
		SubscribeEvents: func(ctx context.Context, _ wire.SubscribeEventsParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SubscribeEventsResult, error) {
			seq, err := state.Store.Get().NewestEventSeq(ctx)
			if err != nil {
				return wire.SubscribeEventsResult{}, err
			}
			log, err := server.EventLogID(ctx, state.Store.Get(), state.Boot.CodeHash)
			if err != nil {
				return wire.SubscribeEventsResult{}, err
			}
			return wire.SubscribeEventsResult{Subscribed: true, Place: orchd.EventLogPlace{Seq: seq, Log: log}}, nil
		},
		// A bundled harness links no plexer, so the two things it used to ask its pane directly it now
		// asks orchd, the only process that talks to one.
		EnvironmentLabels: func(ctx context.Context, params wire.EnvironmentLabelsParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.EnvironmentLabelsResult, error) {
			var none wire.EnvironmentLabelsResult
			var labels *orchd.PaneLabels
			read := activeHud(ctx, params.ID).ReadLabels(func(applied orchd.PaneLabels) { labels = &applied })
			select {
			case <-read:
			case <-ctx.Done():
				return none, ctx.Err()
			}
			if labels == nil {
				return none, nil
			}
			return reshape[wire.EnvironmentLabelsResult](*labels)
		},
		PeerView: func(ctx context.Context, params wire.PeerViewParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.PeerViewResult, error) {
			allSpaces := params.AllSpaces != nil && *params.AllSpaces
			return server.PeerView(ctx, state.Store.Get(), params.OwnKey, params.Keys, allSpaces, params.ProjectRoot, nil)
		},
		Notify: func(ctx context.Context, params wire.NotifyParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.NotifyResult, error) {
			current, err := services.Settings.Current()
			if err != nil {
				return wire.NotifyResult{}, err
			}
			display := current.Notification
			host, err := server.HeldAgentHost(ctx, state.Store.Get(), params.Key)
			if err != nil {
				return wire.NotifyResult{}, err
			}
			hud := activeHud(ctx, params.Key)
			if params.NewState == orchd.AgentStateAsking {
				composed, err := notifyEvent(params, map[string]any{"host": host, "type": "asking", "newState": "asking", "askCount": 1, "gaveUp": false})
				if err != nil {
					return wire.NotifyResult{}, err
				}
				hud.Notify(composed, display)
				return wire.NotifyResult{Ok: true}, nil
			}
			composed, err := notifyEvent(params, map[string]any{"host": host, "type": "transition", "newState": params.NewState})
			if err != nil {
				return wire.NotifyResult{}, err
			}
			hud.Notify(composed, display)
			return wire.NotifyResult{Ok: true}, nil
		},
		ReportStatus: func(ctx context.Context, params wire.ReportStatusParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportStatusResult, error) {
			defer state.Wake.Wake()
			ignored, err := HarnessReportIgnored(ctx, state.Store.Get(), params.Key)
			if err != nil || ignored {
				return wire.ReportStatusResult{Ok: true}, err
			}
			accepted, err := server.AcceptStatusReport(ctx, directory, state.Store.Get(), params.Key, params.Status, publish, time.Now().UnixMilli())
			return wire.ReportStatusResult{Ok: orchd.OkOk(accepted.Ok)}, err
		},
		ReportResult: func(ctx context.Context, params wire.ReportResultParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportResultResult, error) {
			defer state.Wake.Wake()
			ignored, err := HarnessReportIgnored(ctx, state.Store.Get(), params.Key)
			if err != nil || ignored {
				return wire.ReportResultResult{Ok: true}, err
			}
			accepted, err := server.AcceptResultReport(ctx, directory, state.Store.Get(), params.Key, params.Result, time.Now().UnixMilli())
			return wire.ReportResultResult{Ok: orchd.OkOk(accepted.Ok)}, err
		},
		ReportPrompt: func(ctx context.Context, params wire.ReportPromptParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportPromptResult, error) {
			defer state.Wake.Wake()
			var delivery server.PromptDelivery
			if params.Delivery != nil {
				delivery = &server.PromptDeliveryValue{Action: orchd.ReportPromptBodyDeliveryAction(params.Delivery.Action), Id: params.Delivery.ID}
			}
			accepted, err := server.AcceptPromptReport(ctx, directory, state.Store.Get(), params.Key, params.Prompt, delivery, publish, time.Now().UnixMilli())
			return wire.ReportPromptResult{Ok: orchd.OkOk(accepted.Ok)}, err
		},
		ReportHarnessEvent: func(ctx context.Context, params wire.ReportHarnessEventParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportHarnessEventResult, error) {
			ignored, err := HarnessReportIgnored(ctx, state.Store.Get(), params.Key)
			if err != nil || ignored {
				return wire.ReportHarnessEventResult{Ok: true}, err
			}
			current, err := services.Settings.Current()
			if err != nil {
				return wire.ReportHarnessEventResult{}, err
			}
			summaryChars := current.Daemon.HarnessEventChars
			for _, reported := range params.Events {
				event, err := server.HarnessEventFromReport(ctx, state.Store.Get(), params.Key, server.ReportedHarnessEvent{Event: reported.Event, At: float64(reported.At), Summary: reported.Summary}, int(summaryChars))
				if err != nil {
					return wire.ReportHarnessEventResult{}, err
				}
				publish(event)
			}
			return wire.ReportHarnessEventResult{Ok: true}, nil
		},
		ToolGate: func(ctx context.Context, params wire.ToolGateParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ToolGateResult, error) {
			ruling, err := server.LockRulingSettings(ctx, state, &params.Key, params.Cwd)
			if err != nil {
				return wire.ToolGateResult{}, err
			}
			return handlers.GateToolCall(ctx, state, ruling, params)
		},
		CommandLock: func(ctx context.Context, params wire.CommandLockParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.CommandLockResult, error) {
			ruling, err := server.LockRulingSettings(ctx, state, params.Agent, params.Cwd)
			if err != nil {
				return wire.CommandLockResult{}, err
			}
			process, err := localprocess.HostedPid(params.Pid, nil)
			if err != nil {
				return wire.CommandLockResult{}, err
			}
			settings := handlers.LockSettings{LockedCommands: ruling.LockedCommands, LockWaitMs: ruling.Timeouts.LockWaitMS}
			request := handlers.LockRequest{Command: params.Command, Cwd: params.Cwd, Agent: params.Agent, Held: params.Held, WaitingSince: params.WaitingSince, Process: process}
			return handlers.LockCommand(ctx, state.Store.Get(), settings, request, publish)
		},
		CommandUnlock: func(ctx context.Context, params wire.CommandUnlockParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.CommandUnlockResult, error) {
			process, err := localprocess.HostedPid(params.Pid, nil)
			if err != nil {
				return wire.CommandUnlockResult{}, err
			}
			return handlers.UnlockCommand(ctx, state.Store.Get(), process)
		},
		Status: withState(state, handlers.StatusAnywhere),
		PeerStatus: withContext(state, func(ctx context.Context, state *server.DaemonState, _ wire.PeerStatusParams, request types.RpcRequestContext) (wire.PeerStatusResult, error) {
			return handlers.PeerStatus(ctx, state, request)
		}),
		Attach: func(ctx context.Context, params wire.AttachParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.AttachResult, error) {
			open, err := state.Store.Get().SelectOpenOutboxForTarget(ctx, params.Key)
			if err != nil {
				return wire.AttachResult{}, err
			}
			return wire.AttachResult{Attached: true, Open: float64(len(open))}, nil
		},
		Dispatch: withState(state, handlers.Dispatch),
		Enqueue:  withState(state, handlers.Enqueue),
		Message: func(ctx context.Context, params wire.MessageParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.MessageResult, error) {
			return Waking(state, func(ctx context.Context, params wire.MessageParams) (wire.MessageResult, error) {
				return handlers.Message(ctx, state, params)
			})(ctx, params)
		},
		SpawnHeadless: withContext(state, func(ctx context.Context, state *server.DaemonState, params wire.SpawnHeadlessParams, request types.RpcRequestContext) (wire.SpawnHeadlessResult, error) {
			return handlers.SpawnHeadless(ctx, state, params, request.Peer)
		}),
		Spawn:          withDeps(state, spawnindex.SpawnAgents),
		Tile:           withDeps(state, spawnindex.TileAgent),
		CouncilConvene: withDeps(state, council.ConveneCouncil),
		CouncilRound:   withState(state, council.CouncilRound),
		CouncilMessage: withState(state, council.CouncilMessage),
		CouncilClose:   withState(state, council.CloseCouncilNamed),
		CouncilScores:  withState(state, council.CouncilScores),
		Tab:            withState(state, tabs.TabVerb),
		SetModel:       withState(state, handlers.SetModel),
		Lifecycle:      withState(state, handlers.ApplyLifecycle),
		ClearSession:   withState(state, handlers.ClearSession),
		Abort:          withState(state, handlers.AbortAnywhere),
		AgentClosed: func(ctx context.Context, params wire.AgentClosedParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.AgentClosedResult, error) {
			closed, err := handlers.CloseAnywhere(ctx, state, params)
			state.Wake.Wake()
			return closed, err
		},
		AdoptAgent:     withState(state, handlers.AdoptPaneAgent),
		Detach:         withState(state, handlers.Detach),
		Adopt:          withState(state, handlers.Adopt),
		Rename:         withState(state, handlers.Rename),
		Reap:           withState(state, handlers.Reap),
		ReapCandidates: withState(state, handlers.ReapCandidateList),
		Reclaim:        withStore(state, handlers.Reclaim),
		SetHandle:      withStore(state, handlers.MoveHandle),
		Spaces: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SpacesResult, error) {
			return handlers.SpaceListings(ctx, state)
		},
		SpaceFocus:  withState(state, handlers.FocusSpace),
		SpaceCreate: withState(state, handlers.CreateSpace),
		SpaceRename: withState(state, handlers.RenameSpace),
		SpaceDelete: withState(state, handlers.DeleteSpace),
		Grants: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.GrantsResult, error) {
			grants, err := installGrants(ctx)
			if err != nil {
				return wire.GrantsResult{}, err
			}
			return handlers.ListGrantsEverywhere(ctx, state, grants)
		},
		GrantSigner: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.GrantSignerResult, error) {
			grants, err := installGrants(ctx)
			if err != nil {
				return wire.GrantSignerResult{}, err
			}
			return handlers.ReadSigner(ctx, state, grants)
		},
		Hosts: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.HostsResult, error) {
			views, err := state.Hosts.Views(ctx)
			return wire.HostsResult{Hosts: views}, err
		},
		HostCheck:     withState(state, handlers.CheckHost),
		HostForget:    withState(state, handlers.ForgetHost),
		HostScan:      withRunner(state, handlers.ScanHost),
		HostTrust:     withRunner(state, handlers.TrustHost),
		HostKey:       withRunner(state, handlers.HostKey),
		HostAuthorize: handlers.AuthorizeHostHandler(state),
		AgentRead:     withState(state, handlers.ReadAgentAnywhere),
		AgentPane:     withState(state, handlers.PaneAnywhere),
		AgentWait:     withState(state, handlers.WaitAnywhere),
		EndStreams: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.EndStreamsResult, error) {
			return handlers.EndStreams(ctx, state)
		},
		Reviews: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReviewsResult, error) {
			return handlers.ReviewsOf(ctx, state, run.Exec)
		},
		AgentWorktree: withRunner(state, handlers.AgentWorktree),
		PeerWorktree: func(ctx context.Context, params wire.PeerWorktreeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerWorktreeResult, error) {
			act := handlers.PeerWorktreeHandler(state, run.Exec)
			id := ReceiptID(request)
			if id == nil {
				return act(ctx, params, emit, request)
			}
			answer, err := state.Receipts.Once(*id, func() (any, error) { return act(ctx, params, emit, request) })
			if err != nil {
				return wire.PeerWorktreeResult{}, err
			}
			return onceResult[wire.PeerWorktreeResult]("peer-worktree", answer)
		},
		SettingsRead:  withContext(state, handlers.ReadSettings),
		SettingsWrite: withContext(state, handlers.WriteSettings),
		SkillsInstall: withContext(state, handlers.InstallSkillsOn),
		PromptEntries: withContext(state, handlers.ChangePromptEntriesOn),
		SettingsReload: func(_ context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SettingsReloadResult, error) {
			state.Mu.Lock()
			watch := state.SettingsWatch
			state.Mu.Unlock()
			if watch != nil {
				watch.Reload()
			}
			return wire.SettingsReloadResult{Ok: true}, nil
		},
		HarnessCatalogues: withContext(state, handlers.HarnessCatalogues),
		CatalogueRefresh:  withContext(state, handlers.RefreshCatalogues),
		AdmitModel: withState(state, func(ctx context.Context, state *server.DaemonState, params wire.AdmitModelParams) (wire.AdmitModelResult, error) {
			return admission.AdmitModelFor(ctx, state, state.PackageRoot(), params)
		}),
		HarnessFilesSync: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.HarnessFilesSyncResult, error) {
			return handlers.SyncHarnessFiles(ctx, state)
		},
		PeerGrants: withContext(state, func(ctx context.Context, state *server.DaemonState, _ wire.PeerGrantsParams, request types.RpcRequestContext) (wire.PeerGrantsResult, error) {
			return handlers.PeerGrants(ctx, state.Store.Get(), request)
		}),
		PeerGrant: withContext(state, func(ctx context.Context, state *server.DaemonState, params wire.PeerGrantParams, request types.RpcRequestContext) (wire.PeerGrantResult, error) {
			return handlers.PeerGrant(ctx, state.Store.Get(), params, request, time.Now())
		}),
		PeerDrive: func(ctx context.Context, params wire.PeerDriveParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerDriveResult, error) {
			id := ReceiptID(request)
			if id == nil {
				return handlers.PeerDrive(ctx, state, params, request)
			}
			answer, err := state.Receipts.Once(*id, func() (any, error) { return handlers.PeerDrive(ctx, state, params, request) })
			if err != nil {
				return wire.PeerDriveResult{}, err
			}
			return onceResult[wire.PeerDriveResult]("peer-drive", answer)
		},
		Grant:          withGrants(state, handlers.DecideGrantAnywhere),
		GrantChallenge: withGrants(state, handlers.ChallengeGrantAnywhere),
		GrantSigned:    withGrants(state, handlers.ApproveSignedAnywhere),
		GrantTest: withGrants(state, func(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantTestParams) (wire.GrantTestResult, error) {
			return handlers.TestSigner(ctx, state, settings, params)
		}),
		GrantSignerSet: withGrants(state, func(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantSignerSetParams) (wire.GrantSignerSetResult, error) {
			return handlers.SetSigner(ctx, state, settings, params)
		}),
		QueueList: withStore(state, func(ctx context.Context, db *store.Store, params wire.QueueListParams) (wire.QueueListResult, error) {
			return handlers.ListQueued(ctx, db, orchd.QueueListParams{History: params.History})
		}),
		QueueCancel: withStore(state, func(ctx context.Context, db *store.Store, params wire.QueueCancelParams) (wire.QueueCancelResult, error) {
			return handlers.CancelQueued(ctx, db, queueTarget{Target: params.Target, By: params.By})
		}),
		QueueEdit: withStore(state, func(ctx context.Context, db *store.Store, params wire.QueueEditParams) (wire.QueueEditResult, error) {
			return handlers.EditQueued(ctx, db, queueEdit{Target: params.Target, By: params.By, Text: params.Text})
		}),
		QueueTakeOn: withStore(state, func(ctx context.Context, db *store.Store, params wire.QueueTakeOnParams) (wire.QueueTakeOnResult, error) {
			return handlers.TakeOnQueued(ctx, db, queueTakeOn{Target: params.Target, Taker: params.Taker})
		}),
		QueueReap: withStore(state, func(ctx context.Context, db *store.Store, params wire.QueueReapParams) (wire.QueueReapResult, error) {
			return handlers.ReapQueued(ctx, db, queueTarget{Target: params.Target, By: params.By})
		}),
		QueueIntake: withStore(state, func(ctx context.Context, db *store.Store, params wire.QueueIntakeParams) (wire.QueueIntakeResult, error) {
			return handlers.IntakeQueued(ctx, db, orchd.QueueIntakeBody{By: params.By, Agent: params.Agent, Space: params.Space, Close: params.Close})
		}),
		Clean: func(ctx context.Context, params wire.CleanParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.CleanResult, error) {
			install, err := server.InstallSettings(ctx, state)
			if err != nil {
				return wire.CleanResult{}, err
			}
			return handlers.CleanStore(ctx, directory, state.Store.Get(), install.Worktrees, services.Logger, orchd.CleanBody{All: params.All, WorktreesIn: params.WorktreesIn}, time.Now(), run.Exec)
		},
		Fleet:         withState(state, handlers.FleetSnapshot),
		Capacity:      withState(state, handlers.CapacityOf),
		Runs:          withState(state, handlers.RunsOf),
		Run:           withStore(state, handlers.RunOf),
		AgentStatus:   withStore(state, handlers.AgentStatusOf),
		ProcessLive:   withStore(state, handlers.ProcessLive),
		ResolveTarget: withState(state, handlers.ResolveTargetEntity),
		Self: withStore(state, func(ctx context.Context, db *store.Store, params wire.SelfParams) (wire.SelfResult, error) {
			return self.CallerSelf(ctx, db, callerParams{Caller: params.Caller})
		}),
		ResolveLifecycle: withState(state, handlers.ResolveLifecycleEntity),
		CloseTargets:     withState(state, handlers.CloseTargets),
		OwnedAgents:      withState(state, handlers.OwnedAgents),
		Orphans: func(ctx context.Context, _ wire.OrphansParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.OrphansResult, error) {
			return handlers.Orphans(ctx, state)
		},
		Orchs: withStore(state, func(ctx context.Context, db *store.Store, params wire.OrchsParams) (wire.OrchsResult, error) {
			orchs, err := server.PeerOrchs(ctx, db, params.Caller)
			return wire.OrchsResult{Orchs: orchs}, err
		}),
		OrchPair: withStore(state, func(ctx context.Context, db *store.Store, params wire.OrchPairParams) (wire.OrchPairResult, error) {
			return server.PairOrchs(ctx, db, params, time.Now)
		}),
		OrchUnpair: withStore(state, server.UnpairOrchs),
		MailText: withStore(state, func(ctx context.Context, db *store.Store, params wire.MailTextParams) (wire.MailTextResult, error) {
			mail, err := server.ReadMail(ctx, db, params.Caller, params.Code)
			if err != nil {
				return wire.MailTextResult{}, err
			}
			return reshape[wire.MailTextResult](mail)
		}),
		Question:     withWaiters(state, waiters, handlers.RecordAgentQuestion),
		AwaitAnswer:  withWaiters(state, waiters, handlers.AwaitAnswer),
		DropQuestion: withWaiters(state, waiters, handlers.DropAgentQuestion),
		Questions:    withState(state, handlers.ListPendingQuestions),
		Ack: withState(state, func(ctx context.Context, state *server.DaemonState, params wire.AckParams) (wire.AckResult, error) {
			acked, err := server.AckOutboxRow(ctx, state, params.ID)
			if err != nil {
				return wire.AckResult{}, err
			}
			return wire.AckResult{Ok: orchd.OkOk(acked["ok"])}, nil
		}),
		ControlOutcome: withStore(state, func(ctx context.Context, db *store.Store, params wire.ControlOutcomeParams) (wire.ControlOutcomeResult, error) {
			var applied *types.ControlApplied
			if params.Applied != nil {
				applied = &types.ControlApplied{Model: params.Applied.Model}
				if params.Applied.Thinking != nil {
					thinking := types.ThinkingLevel(*params.Applied.Thinking)
					applied.Thinking = &thinking
				}
			}
			report := types.ControlOutcomeReport{
				ControlOutcome: types.ControlOutcome{ID: params.ID, Command: params.Command, Requested: types.ControlRequested{Model: params.Requested.Model}, Applied: applied, Error: params.Error},
				Key:            params.Key,
			}
			if err := server.RecordControlOutcome(ctx, directory, report, db, time.Now); err != nil {
				return wire.ControlOutcomeResult{}, err
			}
			return wire.ControlOutcomeResult{Ok: true}, nil
		}),
		Reload: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReloadResult, error) {
			server.RestartOrchd(state, server.DefaultOwnershipDeps())
			return wire.ReloadResult{Ok: true}, nil
		},
		UpdateCheck: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.UpdateCheckResult, error) {
			install, err := server.InstallSettings(ctx, state)
			if err != nil {
				return wire.UpdateCheckResult{}, err
			}
			manifest, err := installedManifest()
			if err != nil {
				return wire.UpdateCheckResult{}, err
			}
			return server.CheckRelease(ctx, install.Update, manifest, nil)
		},
		Update: func(ctx context.Context, params wire.UpdateParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.UpdateResult, error) {
			install, err := server.InstallSettings(ctx, state)
			if err != nil {
				return wire.UpdateResult{}, err
			}
			manifest, err := installedManifest()
			if err != nil {
				return wire.UpdateResult{}, err
			}
			update := server.UpdateParams{Version: params.Version, ActorIsOperator: params.ActorIsOperator != nil && *params.ActorIsOperator}
			return server.UpdateOrch(ctx, install.Update, manifest, nil, update, run.Exec, func() { server.RestartOrchd(state, server.DefaultOwnershipDeps()) })
		},
	}

	// The handler sets other files own are part of the table too, each under its method's name.
	machine := handlers.MachineHandlers(state)
	typed.Doctor = machine.Doctor
	typed.SetupPrerequisites = machine.SetupPrerequisites
	typed.SetupInstall = machine.SetupInstall
	typed.SetupIntegrate = machine.SetupIntegrate
	typed.NotifierProbe = machine.NotifierProbe
	typed.PlexersAvailable = machine.PlexersAvailable
	typed.NotifyTest = machine.NotifyTestMethod
	screens := handlers.ScreenHandlers(state, func() types.PtyHolder { return state.Held })
	typed.AttachScreen = screens.AttachScreen
	typed.PeerAttachScreen = screens.PeerAttachScreen
	typed.ScreenInput = screens.ScreenInput
	typed.ScreenResize = screens.ScreenResize
	typed.ScreenDetach = screens.ScreenDetach
	identity, err := hosts.HostIdentity()
	if err != nil {
		return nil, err
	}
	peers := handlers.NewPeerHandlers(func() orchd.HostIdentity { return identity }, handlers.AgentReaderOf(state))
	typed.PeerAlive = peers.PeerAlive
	typed.PeerRead = peers.PeerRead
	typed.PeerQuestions = peers.PeerQuestions

	table := typed.Table()
	for _, name := range governedMethods {
		if handler, ok := table[name]; ok {
			table[name] = governedAs(state, handler, false)
		}
	}
	for _, name := range governedOrPeerMethods {
		if handler, ok := table[name]; ok {
			table[name] = governedAs(state, handler, true)
		}
	}
	return table, nil
}

// governedMethods are the methods whose params are stamped with who asked before they are decoded.
var governedMethods = []string{
	"dispatch", "message", "spawn", "tile", "council-convene", "council-round", "council-message", "council-close",
	"tab", "set-model", "lifecycle", "clear-session", "abort", "agent-closed", "adopt-agent", "detach", "adopt", "rename",
	"reap", "reap-candidates", "reclaim", "set-handle", "space-create", "space-rename", "space-delete", "agent-pane",
	"agent-worktree", "grant", "grant-challenge", "grant-signed", "grant-test", "grant-signer-set", "queue-cancel",
	"queue-edit", "queue-take-on", "queue-reap", "queue-intake", "clean", "update",
}

// governedOrPeerMethods are the governed methods a linked host may also ask.
var governedOrPeerMethods = []string{"spawn-headless", "settings-read", "settings-write", "skills-install", "prompt-entries"}

// governedAs wraps a handler so it is stamped with who asked, or lets a linked host's request through.
func governedAs(state *server.DaemonState, handler types.RpcHandler, orPeer bool) types.RpcHandler {
	if handler == nil {
		return nil
	}
	if orPeer {
		return server.GovernedOrPeer(state, handler)
	}
	return server.Governed(state, handler)
}
