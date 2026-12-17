// Package table is the one handler table orchd serves: every RPC method, bound to one daemon state.
// It lives apart from the boot so a test can serve the real daemon in-process.
package table

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	spawnindex "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/tabs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// waking is one handler that wakes the work loop once it has run.
func waking[P, R any](state *server.DaemonState, handler func(ctx context.Context, params P) (R, error)) func(ctx context.Context, params P) (R, error) {
	return func(ctx context.Context, params P) (R, error) {
		result, err := handler(ctx, params)
		state.Wake.Wake()
		return result, err
	}
}

// harnessReportIgnored reports whether a harness report about `key` is ignored: orchd owns the state of
// an agent whose form it reports itself.
func harnessReportIgnored(ctx context.Context, db *store.Store, key string) (bool, error) {
	view, err := db.AgentView(ctx, types.AgentId(key))
	if err != nil {
		return false, err
	}
	if view == nil || !view.Form.Set {
		return false, nil
	}
	return types.FormSessionOwner(types.FormId(view.Form.Value)) == "orchd", nil
}

// receiptID is the id a peer's request is remembered under: one host's ids never meet another's.
func receiptID(context types.RpcRequestContext) *string {
	if !context.Peer.Set || !context.Once.Set {
		return nil
	}
	id := fmt.Sprintf("%s:%s", context.Peer.Value, context.Once.Value)
	return &id
}

// onceReply runs a request once per receipt and reads its answer back as the result its method gives.
func onceReply[R any](receipts *server.Receipts, id string, run func() (R, error)) (R, error) {
	answer, err := receipts.Once(id, func() (json.RawMessage, error) {
		result, err := run()
		if err != nil {
			return nil, err
		}
		return json.Marshal(result)
	})
	var result R
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(answer, &result)
	return result, err
}

// withProcess binds a handler that takes the daemon state, the process a spawn starts worktrees and
// commands with, and the method's params to the signature the handler table takes.
func withProcess[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, process spawn.Process, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		process := spawn.Process{Getenv: state.Getenv, Exec: worktrees.RunWorktreeCommand(ctx, run.Exec), Runner: run.Exec}
		return handler(ctx, state, process, params)
	}
}

// withRunner binds a handler that takes the daemon state, the method's params and the runner that
// starts its commands.
func withRunner[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, params P, runner run.Runner) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		return handler(ctx, state, params, run.Exec)
	}
}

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

// withStoreAt binds a handler that takes the store, the method's params and the time of the call.
func withStoreAt[P, R any](state *server.DaemonState, handler func(ctx context.Context, db *store.Store, params P, now time.Time) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		return handler(ctx, state.Store.Get(), params, state.Clock())
	}
}

// withGrants binds a handler that takes the store, the global file's grant settings and the method's params.
func withGrants[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return func(ctx context.Context, params P, _ types.RpcEventEmitter, _ types.RpcRequestContext) (R, error) {
		install, err := state.Services.GlobalSettings()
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

// notifyEvent composes the event a hud shows from what a harness reported and what orchd adds to it.
func notifyEvent(params wire.NotifyParams, host orchd.HostIdentity, asking bool) (types.BridgeNotifyEvent, error) {
	if asking {
		return orchd.NewNotifyEventAsking(orchd.NotifyEventAsking{
			Agent: params.Agent, AskCount: 1, Cost: params.Cost, GaveUp: false, Host: host,
			Key: params.Key, LastError: params.LastError, Model: params.Model,
			NewState: orchd.NotifyEventAskingNewState(params.NewState), OldState: params.OldState,
			Space: params.Space, Tab: params.Tab, Task: params.Task, Ts: params.Ts,
			Type: orchd.NotifyEventAskingType("asking"),
		})
	}
	return orchd.NewNotifyEventTransition(orchd.NotifyEventTransition{
		Agent: params.Agent, Cost: params.Cost, Host: host, Key: params.Key,
		LastError: params.LastError, Model: params.Model,
		NewState: orchd.TransitionState(params.NewState), OldState: params.OldState,
		Space: params.Space, Tab: params.Tab, Task: params.Task, Ts: params.Ts,
		Type: orchd.NotifyEventTransitionType("transition"),
	})
}

// RpcHandlers is the handler of every RPC method, bound to one daemon state.
func RpcHandlers(state *server.DaemonState, facts launch.HostFacts) (types.RpcHandlers, error) {
	typed := wire.Handlers{
		Status: withState(state, handlers.StatusAnywhere),
		PeerStatus: withContext(state, func(ctx context.Context, state *server.DaemonState, _ wire.PeerStatusParams, request types.RpcRequestContext) (wire.PeerStatusResult, error) {
			return handlers.PeerStatus(ctx, state, request)
		}),
		Dispatch: withState(state, handlers.Dispatch),
		Enqueue:  withState(state, handlers.Enqueue),
		Message: func(ctx context.Context, params wire.MessageParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.MessageResult, error) {
			return waking(state, func(ctx context.Context, params wire.MessageParams) (wire.MessageResult, error) {
				return handlers.Message(ctx, state, params)
			})(ctx, params)
		},
		SpawnHeadless: withContext(state, func(ctx context.Context, state *server.DaemonState, params wire.SpawnHeadlessParams, request types.RpcRequestContext) (wire.SpawnHeadlessResult, error) {
			return handlers.SpawnHeadless(ctx, state, params, request.Peer)
		}),
		Spawn:          withProcess(state, spawnindex.SpawnAgents),
		Tile:           withProcess(state, spawnindex.TileAgent),
		CouncilConvene: withProcess(state, council.ConveneCouncil),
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
		Reclaim:        withStoreAt(state, handlers.Reclaim),
		SetHandle: func(ctx context.Context, params wire.SetHandleParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SetHandleResult, error) {
			return handlers.MoveHandle(ctx, state.Here, state.Store.Get(), params, state.Clock())
		},
		Spaces: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SpacesResult, error) {
			return handlers.SpaceListings(ctx, state)
		},
		SpaceFocus:  withState(state, handlers.FocusSpace),
		SpaceCreate: withState(state, handlers.CreateSpace),
		SpaceRename: withState(state, handlers.RenameSpace),
		SpaceDelete: withState(state, handlers.DeleteSpace),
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
		AgentWorktree:     withRunner(state, handlers.AgentWorktree),
		SettingsRead:      withContext(state, handlers.ReadSettings),
		SettingsWrite:     withContext(state, handlers.WriteSettings),
		SkillsInstall:     withContext(state, handlers.InstallSkillsOn),
		PromptEntries:     withContext(state, handlers.ChangePromptEntriesOn),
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
			return handlers.PeerGrant(ctx, state.Store.Get(), params, request, state.Clock())
		}),
		Grant:          withGrants(state, handlers.DecideGrantAnywhere),
		GrantChallenge: withGrants(state, handlers.ChallengeGrantAnywhere),
		GrantSigned:    withGrants(state, handlers.ApproveSignedAnywhere),
		GrantTest: withGrants(state, func(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantTestParams) (wire.GrantTestResult, error) {
			return handlers.TestSigner(ctx, state, settings, params)
		}),
		GrantSignerSet: withGrants(state, func(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantSignerSetParams) (wire.GrantSignerSetResult, error) {
			return handlers.SetSigner(ctx, state, settings, params)
		}),
		QueueList: withStoreAt(state, func(ctx context.Context, db *store.Store, params wire.QueueListParams, now time.Time) (wire.QueueListResult, error) {
			return handlers.ListQueued(ctx, db, orchd.QueueListParams{History: params.History}, now)
		}),
		QueueCancel: withStoreAt(state, func(ctx context.Context, db *store.Store, params wire.QueueCancelParams, now time.Time) (wire.QueueCancelResult, error) {
			return handlers.CancelQueued(ctx, db, handlers.CancelQueuedParams{Target: params.Target, By: params.By}, now)
		}),
		QueueEdit: withStoreAt(state, func(ctx context.Context, db *store.Store, params wire.QueueEditParams, now time.Time) (wire.QueueEditResult, error) {
			return handlers.EditQueued(ctx, db, handlers.EditQueuedParams{Target: params.Target, By: params.By, Text: params.Text}, now)
		}),
		QueueTakeOn: withStoreAt(state, func(ctx context.Context, db *store.Store, params wire.QueueTakeOnParams, now time.Time) (wire.QueueTakeOnResult, error) {
			return handlers.TakeOnQueued(ctx, db, handlers.TakeOnQueuedParams{Target: params.Target, Taker: types.AgentId(params.Taker)}, now)
		}),
		QueueReap: withStore(state, func(ctx context.Context, db *store.Store, params wire.QueueReapParams) (wire.QueueReapResult, error) {
			return handlers.ReapQueued(ctx, db, handlers.ReapQueuedParams{Target: params.Target, By: params.By})
		}),
		QueueIntake: withStoreAt(state, func(ctx context.Context, db *store.Store, params wire.QueueIntakeParams, now time.Time) (wire.QueueIntakeResult, error) {
			return handlers.IntakeQueued(ctx, db, orchd.QueueIntakeBody{By: params.By, Agent: params.Agent, Space: params.Space, Close: params.Close}, now)
		}),
		Fleet:       withState(state, handlers.FleetSnapshot),
		Capacity:    withState(state, handlers.CapacityOf),
		Runs:        withState(state, handlers.RunsOf),
		Run:         withStore(state, handlers.RunOf),
		AgentStatus: withStore(state, handlers.AgentStatusOf),
		ProcessLive: withStore(state, func(ctx context.Context, db *store.Store, params wire.ProcessLiveParams) (wire.ProcessLiveResult, error) {
			return handlers.ProcessLive(ctx, state.Liveness, db, params)
		}),
		ResolveTarget: withState(state, handlers.ResolveTargetEntity),
		Self: withStore(state, func(ctx context.Context, db *store.Store, params wire.SelfParams) (wire.SelfResult, error) {
			return self.CallerSelf(ctx, state.Here, db, state.Presence, self.CallerSelfParams{Caller: params.Caller})
		}),
		ResolveLifecycle: withState(state, handlers.ResolveLifecycleEntity),
		CloseTargets:     withState(state, handlers.CloseTargets),
		OwnedAgents:      withState(state, handlers.OwnedAgents),
		Orphans: func(ctx context.Context, _ wire.OrphansParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.OrphansResult, error) {
			return handlers.Orphans(ctx, state)
		},
		Orchs: withStore(state, func(ctx context.Context, db *store.Store, params wire.OrchsParams) (wire.OrchsResult, error) {
			orchs, err := server.PeerOrchs(ctx, state.Here, state.Liveness, db, params.Caller)
			return wire.OrchsResult{Orchs: orchs}, err
		}),
		OrchPair: withStore(state, func(ctx context.Context, db *store.Store, params wire.OrchPairParams) (wire.OrchPairResult, error) {
			return server.PairOrchs(ctx, state.Here, db, params, state.Clock)
		}),
		OrchUnpair: func(ctx context.Context, params orchd.OrchPairRequest, _ types.RpcEventEmitter, _ types.RpcRequestContext) (orchd.Ok, error) {
			return server.UnpairOrchs(ctx, state.Here, state.Store.Get(), params)
		},
		Question:     withState(state, handlers.RecordAgentQuestion),
		AwaitAnswer:  withState(state, handlers.AwaitAnswer),
		DropQuestion: withState(state, handlers.DropAgentQuestion),
		Questions:    withState(state, handlers.ListPendingQuestions),
		Reload: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReloadResult, error) {
			restartAfterReply(ctx, state)
			return wire.ReloadResult{Ok: true}, nil
		},
	}
	fillDaemonHandlers(&typed, state)
	fillPeerHandlers(&typed, state)
	fillReportStatusHandlers(&typed, state)
	fillHarnessEventHandlers(&typed, state)
	fillNotifyHandlers(&typed, state)
	fillCommandHandlers(&typed, state)
	fillUpdateHandlers(&typed, state)
	fillGrantSettingsHandlers(&typed, state)

	// The handler sets other files own are part of the table too, each under its method's name.
	machine := handlers.MachineHandlers(state, facts)
	typed.Doctor = machine.Doctor
	typed.SetupPrerequisites = machine.SetupPrerequisites
	typed.SetupInstall = machine.SetupInstall
	typed.SetupIntegrate = machine.SetupIntegrate
	typed.NotifierProbe = machine.NotifierProbe
	typed.PlexersAvailable = machine.PlexersAvailable
	typed.NotifyTest = machine.NotifyTestMethod
	screens := handlers.ScreenHandlers(state, func() handlers.HeldPtys { return state.Held })
	typed.AttachScreen = screens.AttachScreen
	typed.PeerAttachScreen = screens.PeerAttachScreen
	typed.ScreenInput = screens.ScreenInput
	typed.ScreenResize = screens.ScreenResize
	typed.ScreenDetach = screens.ScreenDetach
	identity, err := state.Here.Identity()
	if err != nil {
		return nil, err
	}
	peers := handlers.NewPeerHandlers(state.Here, func() orchd.HostIdentity { return identity }, handlers.AgentReaderOf(state), state.Probe)
	typed.PeerAlive = peers.PeerAlive
	typed.PeerRead = peers.PeerRead
	typed.PeerQuestions = peers.PeerQuestions

	table := typed.Table()
	governanceByMethod := map[string]governance{
		"dispatch": governedByCaller, "message": governedByCaller, "spawn": governedByCaller, "tile": governedByCaller,
		"council-convene": governedByCaller, "council-round": governedByCaller, "council-message": governedByCaller,
		"council-close": governedByCaller, "tab": governedByCaller, "set-model": governedByCaller,
		"lifecycle": governedByCaller, "clear-session": governedByCaller, "abort": governedByCaller,
		"agent-closed": governedByCaller, "adopt-agent": governedByCaller, "detach": governedByCaller,
		"adopt": governedByCaller, "rename": governedByCaller, "reap": governedByCaller,
		"reap-candidates": governedByCaller, "reclaim": governedByCaller, "set-handle": governedByCaller,
		"space-create": governedByCaller, "space-rename": governedByCaller, "space-delete": governedByCaller,
		"agent-pane": governedByCaller, "agent-worktree": governedByCaller, "grant": governedByCaller,
		"grant-challenge": governedByCaller, "grant-signed": governedByCaller, "grant-test": governedByCaller,
		"grant-signer-set": governedByCaller, "queue-cancel": governedByCaller, "queue-edit": governedByCaller,
		"queue-take-on": governedByCaller, "queue-reap": governedByCaller, "queue-intake": governedByCaller,
		"clean": governedByCaller, "update": governedByCaller,
		"spawn-headless": governedOrPeer, "settings-read": governedOrPeer, "settings-write": governedOrPeer,
		"skills-install": governedOrPeer, "prompt-entries": governedOrPeer,
	}
	for name, handler := range table {
		if governance := governanceByMethod[name]; governance != ungoverned {
			table[name] = governedAs(state, handler, governance == governedOrPeer)
		}
	}
	return table, nil
}

// fillDaemonHandlers sets the handlers that report the daemon itself: its status, its event stream,
// its mail and its outbox attachments.
func fillDaemonHandlers(typed *wire.Handlers, state *server.DaemonState) {
	typed.DaemonStatus = func(_ context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.DaemonStatusResult, error) {
		state.Mu.Lock()
		defer state.Mu.Unlock()
		running := func(on bool) orchd.Subsystem {
			if on {
				return orchd.Subsystem("running")
			}
			return orchd.Subsystem("stopped")
		}
		result := wire.DaemonStatusResult{
			Pid:       int64(os.Getpid()),
			StartedAt: state.Boot.StartedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
			UptimeSec: state.Clock().Sub(state.Boot.StartedAt).Milliseconds() / units.MSPerSecond,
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
		result.Subsystems.SettingsWatch = running(state.Services.SettingsHandler.Following())
		return result, nil
	}
	typed.SubscribeEvents = func(ctx context.Context, _ wire.SubscribeEventsParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SubscribeEventsResult, error) {
		seq, err := state.Store.Get().NewestEventSeq(ctx)
		if err != nil {
			return wire.SubscribeEventsResult{}, err
		}
		log, err := server.EventLogID(ctx, state.Store.Get(), state.Boot.CodeHash, state.Clock())
		if err != nil {
			return wire.SubscribeEventsResult{}, err
		}
		return wire.SubscribeEventsResult{Subscribed: true, Place: orchd.EventLogPlace{Seq: seq, Log: log}}, nil
	}
	typed.MailText = withStore(state, func(ctx context.Context, db *store.Store, params wire.MailTextParams) (wire.MailTextResult, error) {
		mail, err := server.ReadMail(ctx, state.Here, db, params.Caller, params.Code)
		if err != nil {
			return wire.MailTextResult{}, err
		}
		return wire.MailTextResult{Id: string(mail.ID), Text: mail.Text}, nil
	})
	typed.Attach = func(ctx context.Context, params wire.AttachParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.AttachResult, error) {
		open, err := state.Store.Get().SelectOpenOutboxForTarget(ctx, params.Key)
		if err != nil {
			return wire.AttachResult{}, err
		}
		return wire.AttachResult{Attached: true, Open: float64(len(open))}, nil
	}
}

// fillPeerHandlers sets the handlers that answer for a bundled harness's pane and for linked peers.
func fillPeerHandlers(typed *wire.Handlers, state *server.DaemonState) {
	// A bundled harness links no plexer, so the two things it used to ask its pane directly it now
	// asks orchd, the only process that talks to one.
	typed.EnvironmentLabels = func(ctx context.Context, params wire.EnvironmentLabelsParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.EnvironmentLabelsResult, error) {
		var none wire.EnvironmentLabelsResult
		var labels *orchd.PaneLabels
		read := state.Backends.ActivePaneHud(ctx, state.Records(), &params.Id).ReadLabels(func(applied orchd.PaneLabels) { labels = &applied })
		select {
		case <-read:
		case <-ctx.Done():
			return none, ctx.Err()
		}
		if labels == nil {
			return none, nil
		}
		return *labels, nil
	}
	typed.PeerView = func(ctx context.Context, params wire.PeerViewParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.PeerViewResult, error) {
		allSpaces := params.AllSpaces.Set && params.AllSpaces.Value
		return server.PeerView(ctx, state.Liveness, state.Store.Get(), state.Presence, params.OwnKey, params.Keys, allSpaces, params.ProjectRoot)
	}
	typed.PeerWorktree = func(ctx context.Context, params wire.PeerWorktreeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerWorktreeResult, error) {
		act := handlers.PeerWorktreeHandler(state, run.Exec)
		id := receiptID(request)
		if id == nil {
			return act(ctx, params, emit, request)
		}
		return onceReply(state.Receipts, *id, func() (wire.PeerWorktreeResult, error) { return act(ctx, params, emit, request) })
	}
	typed.PeerDrive = func(ctx context.Context, params wire.PeerDriveParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerDriveResult, error) {
		id := receiptID(request)
		if id == nil {
			return handlers.PeerDrive(ctx, state, params, request)
		}
		return onceReply(state.Receipts, *id, func() (wire.PeerDriveResult, error) { return handlers.PeerDrive(ctx, state, params, request) })
	}
}

// fillReportStatusHandlers sets the handlers an agent uses to report its status, its result and its prompt.
func fillReportStatusHandlers(typed *wire.Handlers, state *server.DaemonState) {
	directory := state.Directory
	publish := makeOrchdPublisher(state)
	typed.ReportStatus = func(ctx context.Context, params wire.ReportStatusParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportStatusResult, error) {
		defer state.Wake.Wake()
		ignored, err := harnessReportIgnored(ctx, state.Store.Get(), params.Key)
		if err != nil || ignored {
			return wire.ReportStatusResult{Ok: true}, err
		}
		accepted, err := server.AcceptStatusReport(ctx, state, directory, state.Store.Get(), state.Control, params.Key, params.Status, publish, state.Clock().UnixMilli())
		return wire.ReportStatusResult{Ok: orchd.OkOk(accepted.Ok)}, err
	}
	typed.ReportResult = func(ctx context.Context, params wire.ReportResultParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportResultResult, error) {
		defer state.Wake.Wake()
		ignored, err := harnessReportIgnored(ctx, state.Store.Get(), params.Key)
		if err != nil || ignored {
			return wire.ReportResultResult{Ok: true}, err
		}
		accepted, err := server.AcceptResultReport(ctx, state, directory, state.Store.Get(), params.Key, params.Result, state.Clock().UnixMilli())
		return wire.ReportResultResult{Ok: orchd.OkOk(accepted.Ok)}, err
	}
	typed.ReportPrompt = func(ctx context.Context, params wire.ReportPromptParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportPromptResult, error) {
		defer state.Wake.Wake()
		var delivery server.PromptDelivery
		if params.Delivery != nil {
			delivery = &server.PromptDeliveryValue{Action: orchd.ReportPromptBodyDeliveryAction(params.Delivery.Action), Id: types.DeliveryId(params.Delivery.Id)}
		}
		accepted, err := server.AcceptPromptReport(ctx, state, directory, state.Store.Get(), state.Control, params.Key, params.Prompt, delivery, publish, state.Clock().UnixMilli())
		return wire.ReportPromptResult{Ok: orchd.OkOk(accepted.Ok)}, err
	}
}

// fillHarnessEventHandlers sets the handler that publishes the events a harness reports, and the tool gate.
func fillHarnessEventHandlers(typed *wire.Handlers, state *server.DaemonState) {
	services := state.Services
	publish := makeOrchdPublisher(state)
	typed.ReportHarnessEvent = func(ctx context.Context, params wire.ReportHarnessEventParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ReportHarnessEventResult, error) {
		ignored, err := harnessReportIgnored(ctx, state.Store.Get(), params.Key)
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
	}
	typed.ToolGate = func(ctx context.Context, params wire.ToolGateParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.ToolGateResult, error) {
		ruling, err := server.LockRulingSettings(ctx, state, orchd.Some(params.Key), params.Cwd)
		if err != nil {
			return wire.ToolGateResult{}, err
		}
		return handlers.GateToolCall(ctx, state, ruling, params)
	}
}

// fillNotifyHandlers sets the handlers that paint an agent's notification on its pane, and that unlock a command.
func fillNotifyHandlers(typed *wire.Handlers, state *server.DaemonState) {
	services := state.Services
	typed.Notify = func(ctx context.Context, params wire.NotifyParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.NotifyResult, error) {
		current, err := services.Settings.Current()
		if err != nil {
			return wire.NotifyResult{}, err
		}
		display := current.Notification
		host, err := server.HeldAgentHost(ctx, state.Store.Get(), params.Key)
		if err != nil {
			return wire.NotifyResult{}, err
		}
		hud := state.Backends.ActivePaneHud(ctx, state.Records(), &params.Key)
		if params.NewState == orchd.AgentStateAsking {
			composed, err := notifyEvent(params, host, true)
			if err != nil {
				return wire.NotifyResult{}, err
			}
			hud.Notify(composed, display)
			return wire.NotifyResult{Ok: true}, nil
		}
		composed, err := notifyEvent(params, host, false)
		if err != nil {
			return wire.NotifyResult{}, err
		}
		hud.Notify(composed, display)
		return wire.NotifyResult{Ok: true}, nil
	}
	typed.CommandUnlock = func(ctx context.Context, params wire.CommandUnlockParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.CommandUnlockResult, error) {
		process, err := processidentity.HostedPid(ctx, state.Here, params.Pid)
		if err != nil {
			return wire.CommandUnlockResult{}, err
		}
		return handlers.UnlockCommand(ctx, state.Store.Get(), &state.Waits.Lock, process)
	}
}

// fillCommandHandlers sets the handlers that take a command's lock, clean the store, and record the
// outbox acks and control outcomes.
func fillCommandHandlers(typed *wire.Handlers, state *server.DaemonState) {
	directory := state.Directory
	services := state.Services
	publish := makeOrchdPublisher(state)
	typed.CommandLock = func(ctx context.Context, params wire.CommandLockParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.CommandLockResult, error) {
		ruling, err := server.LockRulingSettings(ctx, state, params.Agent, params.Cwd)
		if err != nil {
			return wire.CommandLockResult{}, err
		}
		process, err := processidentity.HostedPid(ctx, state.Here, params.Pid)
		if err != nil {
			return wire.CommandLockResult{}, err
		}
		settings := handlers.LockSettings{LockedCommands: ruling.LockedCommands, LockWaitMs: ruling.Timeouts.LockWaitMS}
		request := handlers.LockRequest{Command: params.Command, Cwd: params.Cwd, Agent: params.Agent, Held: params.Held, WaitingSince: params.WaitingSince, Process: process}
		return handlers.LockCommand(ctx, state, state.Store.Get(), state.Presence, settings, request, params.Hold, publish)
	}
	typed.Clean = func(ctx context.Context, params wire.CleanParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.CleanResult, error) {
		install, err := state.Services.GlobalSettings()
		if err != nil {
			return wire.CleanResult{}, err
		}
		return handlers.CleanStore(ctx, state.Here, directory, state.Store.Get(), state.Probe, state.Presence, state.Control, install.Worktrees, services.Logger, orchd.CleanBody{All: params.All, WorktreesIn: params.WorktreesIn}, state.Clock(), run.Exec)
	}
	typed.Ack = withState(state, func(ctx context.Context, state *server.DaemonState, params wire.AckParams) (wire.AckResult, error) {
		acked, err := server.AckOutboxRow(ctx, state, types.DeliveryId(params.Id))
		if err != nil {
			return wire.AckResult{}, err
		}
		return wire.AckResult{Ok: orchd.OkOk(acked["ok"])}, nil
	})
	typed.ControlOutcome = withStore(state, func(ctx context.Context, db *store.Store, params wire.ControlOutcomeParams) (wire.ControlOutcomeResult, error) {
		report := types.ControlOutcomeReport{
			ControlOutcomeBody: orchd.ControlOutcomeBody{Id: params.Id, Command: params.Command, Requested: params.Requested, Applied: params.Applied, Error: params.Error},
			Key:                params.Key,
		}
		if err := server.RecordControlOutcome(ctx, report, db, state.Presence, state.Control, state.Clock); err != nil {
			return wire.ControlOutcomeResult{}, err
		}
		return wire.ControlOutcomeResult{Ok: true}, nil
	})
}

// fillUpdateHandlers sets the handlers that check for a new release and update the orch to it.
func fillUpdateHandlers(typed *wire.Handlers, state *server.DaemonState) {
	typed.UpdateCheck = func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.UpdateCheckResult, error) {
		install, err := state.Services.GlobalSettings()
		if err != nil {
			return wire.UpdateCheckResult{}, err
		}
		manifest, err := util.PackageManifestAt()
		if err != nil {
			return wire.UpdateCheckResult{}, err
		}
		return server.CheckRelease(ctx, install.Update, manifest, nil)
	}
	typed.Update = func(ctx context.Context, params wire.UpdateParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.UpdateResult, error) {
		install, err := state.Services.GlobalSettings()
		if err != nil {
			return wire.UpdateResult{}, err
		}
		manifest, err := util.PackageManifestAt()
		if err != nil {
			return wire.UpdateResult{}, err
		}
		update := server.UpdateParams{Version: params.Version, ActorIsOperator: params.ActorIsOperator.Set && params.ActorIsOperator.Value}
		return server.UpdateOrch(ctx, install.Update, manifest, nil, update, run.Exec, func() { restartAfterReply(ctx, state) })
	}
}

// fillGrantSettingsHandlers sets the handlers that list the grants, name the signer, and reload the settings.
func fillGrantSettingsHandlers(typed *wire.Handlers, state *server.DaemonState) {
	typed.Grants = func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.GrantsResult, error) {
		grants, err := readInstallGrants(state)
		if err != nil {
			return wire.GrantsResult{}, err
		}
		return handlers.ListGrantsEverywhere(ctx, state, grants)
	}
	typed.GrantSigner = func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.GrantSignerResult, error) {
		grants, err := readInstallGrants(state)
		if err != nil {
			return wire.GrantSignerResult{}, err
		}
		return handlers.ReadSigner(ctx, state, grants)
	}
	typed.SettingsReload = func(_ context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SettingsReloadResult, error) {
		if err := state.Services.SettingsHandler.Reload(); err != nil {
			return wire.SettingsReloadResult{}, err
		}
		return wire.SettingsReloadResult{Ok: true}, nil
	}
}

// makeOrchdPublisher returns the function that publishes an orchd event to the daemon's subscribers.
func makeOrchdPublisher(state *server.DaemonState) func(orchd.NotifyEvent) {
	return func(event orchd.NotifyEvent) {
		server.PublishFromOrchd(state, event)
	}
}

// readInstallGrants reads the grant settings of the install.
func readInstallGrants(state *server.DaemonState) (types.GrantSettings, error) {
	install, err := state.Services.GlobalSettings()
	return install.Grants, err
}

// governance is how a method's handler is wrapped before it runs.
type governance int

const (
	ungoverned governance = iota
	governedByCaller
	governedOrPeer
)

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

// restartAfterReply restarts orchd once the reply that asked for it is written. The restart outlives the request.
func restartAfterReply(ctx context.Context, state *server.DaemonState) {
	server.AfterReply(ctx, func() {
		server.NewDaemonOwner(state.Probe, state.Facts()).Restart(context.WithoutCancel(ctx), state)
	})
}
