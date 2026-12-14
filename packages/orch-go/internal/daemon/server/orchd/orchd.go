package orchd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	servercouncil "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	proto "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const (
	// storeBusyTimeout is how long a store write waits on a locked database: the PRAGMA busy_timeout
	// the TypeScript store opens with.
	storeBusyTimeout = 5 * time.Second
)

// exit ends the process. Tests swap it.
var exit = os.Exit

func logFatalAndExit(state *server.DaemonState, kind string, failure any) {
	state.FatalLogged = true
	message := fmt.Sprint(failure)
	if err, ok := failure.(error); ok {
		message = util.ErrorMessage(err)
	}
	state.Services.Logger.Error("daemon.crashed", orchlog.Fields(map[string]any{"kind": kind, "message": message, "trace": util.ErrorTrace(failure)}), nil)
	exit(1)
}

// warnOf logs a failure that stops one step and not the daemon.
func warnOf(logger types.Logger, event string, err error) {
	logger.Warn(event, orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
}

// releaseOwnership lets go of this store's daemon lock and the machine registration.
func releaseOwnership(directory types.OrchDir) error {
	deps := server.DefaultOwnershipDeps()
	lockErr := server.ReleaseDaemonLock(directory)
	registrationErr := server.ReleaseDaemonRegistration(deps)
	return errors.Join(lockErr, registrationErr)
}

// levelFor is the log level orchd runs at: ORCH_LOG_LEVEL, else the one the settings name.
func levelFor(level types.LogLevel) types.LogLevel {
	return settings.LogLevelFor(os.Getenv, settings.LogSettings{Logging: settings.LogLevelSettings{Level: level}})
}

// runOutboxLoop drains the outbox, then waits until it is woken or until the next retry comes due,
// until ctx ends. The wait reads the wake count taken before the drain, so a wake during the drain
// ends the wait at once.
func runOutboxLoop(ctx context.Context, state *server.DaemonState) {
	logger := state.Services.Logger
	for {
		seen := server.OutboxWakeCount()
		if _, err := server.DrainOutbox(ctx, state, handlers.OutboxDeps(state)); err != nil {
			logger.Error("outbox.drain-failed", orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
		}
		if ctx.Err() != nil {
			return
		}
		nowMs := float64(time.Now().UnixMilli())
		wait := server.NoDeadline
		next, found, err := state.Store.Get().SelectNextOutboxAttempt(ctx, nowMs)
		if err != nil {
			logger.Error("outbox.drain-failed", orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
		} else if found {
			wait = time.Duration(next-nowMs) * time.Millisecond
		}
		if _, err := server.OutboxWaitSince(ctx, seen, wait); err != nil {
			return
		}
	}
}

func shutDown(ctx context.Context, state *server.DaemonState, reason string) {
	directory := state.Directory
	logger := state.Services.Logger
	logger.Info("daemon.stopping", orchlog.Fields(map[string]any{"reason": reason}), nil)
	if state.LivenessTick != nil {
		state.LivenessTick.Stop()
	}
	state.Services.SettingsHandler.Stop()
	state.Hosts.CloseAll()
	// Stopping ends every agent whose PTY this orchd holds; `orch daemon stop` asked first.
	if err := server.EndHeldAgents(ctx, state, fmt.Sprintf("stopped (%s)", reason), time.Now); err != nil {
		warnOf(logger, "held.end-failed", err)
	}
	if err := server.EndSessionAgents(ctx); err != nil {
		warnOf(logger, "held-session.end-failed", err)
	}
	state.Held.KillAll()
	state.StopWork()
	if state.WorkLoop != nil {
		<-state.WorkLoop
	}
	if state.Server != nil {
		_ = state.Server.Close()
	}
	presence.FlushPresenceHistory()
	if err := store.CloseAllStores(); err != nil {
		warnOf(logger, "store.close-failed", err)
	}
	if err := releaseOwnership(directory); err != nil {
		warnOf(logger, "daemon.release-failed", err)
	}
	logger.Info("daemon.stopped", orchlog.Fields(map[string]any{"pid": os.Getpid()}), nil)
	exit(0)
}

// modelChoicesOf is the model settings a harness catalogue answers for, as one comparable value.
func modelChoicesOf(current *types.OrchSettings) string {
	if current == nil {
		encoded, _ := json.Marshal([]any{nil, nil})
		return string(encoded)
	}
	encoded, _ := json.Marshal([]any{current.Defaults.Models, current.Models})
	return string(encoded)
}

// claimDaemonOwnership claims both the machine registration and this store's daemon lock, or
// reports refusal.
func claimDaemonOwnership(ctx context.Context, state *server.DaemonState) (bool, error) {
	directory := state.Directory
	answers := server.SocketAnswers(ctx, directory)
	deps := server.DefaultOwnershipDeps()
	registration, err := server.AcquireDaemonRegistration(directory, deps)
	if err != nil {
		return false, err
	}
	if !registration.Acquired {
		live := registration.Registration
		// The refused daemon exits silently, so its log line is the only record of why.
		fields := map[string]any{"reason": "machine registration", "pid": nil, "socket": nil}
		if live != nil {
			fields["reason"] = client.DaemonStartRefusal(*live)
			fields["pid"] = live.Pid
			fields["socket"] = live.Socket
		}
		state.Services.Logger.Warn("daemon.refused", orchlog.Fields(fields), nil)
		return false, nil
	}
	deps.SocketProbe = func(string) bool { return answers }
	locked, err := server.AcquireDaemonLock(directory, deps)
	if err != nil {
		return false, errors.Join(err, server.ReleaseDaemonRegistration(deps))
	}
	if locked {
		return true, nil
	}
	if err := server.ReleaseDaemonRegistration(deps); err != nil {
		return false, err
	}
	state.Services.Logger.Warn("daemon.refused", orchlog.Fields(map[string]any{"reason": "backing store lock"}), nil)
	return false, nil
}

// validateDaemonLaunch rejects a malformed launch credential before trying to claim the daemon.
func validateDaemonLaunch(state *server.DaemonState) error {
	credential := launch.ReadLaunchCredential(os.Getenv)
	if credential.Kind != launch.LaunchMalformed {
		return nil
	}
	state.Services.Logger.Error("launch.invalid-key", orchlog.Fields(map[string]any{"value": credential.Value}), nil)
	quoted, _ := json.Marshal(credential.Value)
	return fmt.Errorf("%s is set but is not an agent id: %s", proto.LaunchEnv, quoted)
}

// daemonPackageRoot is the installed package directory above the running executable.
func daemonPackageRoot() (string, error) {
	executable, err := util.Executable()
	if err != nil {
		return "", err
	}
	return util.PackageRoot(executable)
}

// presenceEvent is the part of a notification event the pane painting reads.
type presenceEvent struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	NewState string   `json:"newState"`
	Cost     *float64 `json:"cost"`
	Task     *string  `json:"task"`
}

// presenceEventOf reads the presence fields of one notify event, by the variant it holds.
func presenceEventOf(event proto.NotifyEvent) (presenceEvent, error) {
	kind, err := event.Kind()
	if err != nil {
		return presenceEvent{}, err
	}
	switch kind {
	case proto.NotifyEventKindTransition:
		variant, err := event.AsTransition()
		if err != nil {
			return presenceEvent{}, err
		}
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState), Cost: variant.Cost, Task: variant.Task}, nil
	case proto.NotifyEventKindAsking:
		variant, err := event.AsAsking()
		if err != nil {
			return presenceEvent{}, err
		}
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState), Cost: variant.Cost, Task: variant.Task}, nil
	case proto.NotifyEventKindMessage:
		variant, err := event.AsMessage()
		if err != nil {
			return presenceEvent{}, err
		}
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState)}, nil
	case proto.NotifyEventKindClosed:
		variant, err := event.AsClosed()
		if err != nil {
			return presenceEvent{}, err
		}
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState)}, nil
	case proto.NotifyEventKindHarness:
		variant, err := event.AsHarness()
		if err != nil {
			return presenceEvent{}, err
		}
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState)}, nil
	case proto.NotifyEventKindTask:
		variant, err := event.AsTask()
		if err != nil {
			return presenceEvent{}, err
		}
		task := variant.Task
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState), Task: &task}, nil
	default:
		return presenceEvent{}, fmt.Errorf("notify event kind %q has no presence fields", kind)
	}
}

// StartDaemon boots orchd and returns its state. A daemon that another holds, or that is refused its
// claim, comes back with nothing started. asMain is whether this process is the daemon itself: only
// then do crashes end the process.
func StartDaemon(ctx context.Context, asMain bool) (*server.DaemonState, error) {
	proc := types.LogProcOrchd
	clientServices, err := services.CreateServices(services.ServicesOptions{Proc: &proc})
	if err != nil {
		return nil, err
	}
	directory := clientServices.OrchDir
	root, err := daemonPackageRoot()
	if err != nil {
		return nil, err
	}
	db, err := store.OpenHandle(ctx, string(directory), storeBusyTimeout)
	if err != nil {
		return nil, err
	}
	entrypoint, err := client.DaemonEntrypoint(os.Getenv)
	if err != nil {
		return nil, err
	}
	boot, err := server.BootState(os.Getenv, entrypoint, time.Now())
	if err != nil {
		return nil, err
	}
	// Everything orchd starts runs on the work context, so stopping the work ends it: a harness the
	// model catalogue asks is a child process, and it stops with orchd.
	workCtx, stopWork := context.WithCancel(context.Background())
	hostOS := string(clientServices.Host.Os)
	models := adapters.CreateModelCatalogue(workCtx, directory, adapters.CatalogueDependencies{
		Store:  db.Get(),
		Logger: clientServices.Logger,
		Runner: run.Exec,
		BinaryStamp: func(bin string) *string {
			stamp := util.BinaryStamp(os.Getenv, bin, hostOS)
			if stamp == "" {
				return nil
			}
			return &stamp
		},
	})
	// Settings are the base layer: composed first, held as state, and every subsystem above is served
	// from them or told of their changes.
	daemonServices := services.DaemonServicesOf(clientServices, models)
	// orchd holds a held or headless agent's process, so its exit is an event: liveness is read at once.
	var state *server.DaemonState
	processEnded := func() {
		if state != nil && state.LivenessTick != nil {
			state.LivenessTick.Pass()
		}
	}
	held := server.NewPtyHold(pty.NodePtyProvider(), pty.HeldScreens, func() types.HeldPtySettings {
		current, err := daemonServices.Settings.Current()
		if err != nil {
			warnOf(daemonServices.Logger, "settings.read-failed", err)
		}
		return types.HeldPtySettings(current.Pty)
	}, func(key string, ended types.PtyExit, screen string) {
		fields := orchlog.Fields(map[string]any{"exitCode": ended.ExitCode, "signal": ended.Signal, "screen": screen})
		logContext := &types.LogContext{AgentID: &key}
		if ended.ExitCode == 0 {
			daemonServices.Logger.Info("held.exit", fields, logContext)
		} else {
			daemonServices.Logger.Warn("held.exit", fields, logContext)
		}
	}, processEnded)
	// orchd is where the backends are composed: each one reads and records its agents through these records.
	registry.RegisterDefaultBackends(ctx, os.Getenv, presence.AgentRecords(db.Get))
	// A reset, reload or answer typed into a held agent reaches its PTY through the held backend.
	registry.BindHeldPtys(held)
	headless.BindHeadlessExit(processEnded)

	wake := server.CreateWakeSignal()
	state = &server.DaemonState{
		Boot:      boot,
		Services:  daemonServices,
		Directory: directory,
		Store:     db,
		Work:      workCtx,
		StopWork:  stopWork,
		Wake:      wake,
		Held:      held,
		Pipes:     nodePipesProvider{},
		Root:      root,
	}
	state.Receipts = server.NewReceipts(func() float64 {
		current, _ := daemonServices.Settings.Current()
		return float64(current.Links.ReceiptTTLMS)
	}, func() float64 { return float64(time.Now().UnixMilli()) })
	capacity := server.NewCapacityCache(directory, db.Get())
	state.Capacity = capacity
	state.Hosts = link.NewHostLinks(ctx, link.HostLinkDeps{
		OrchDir: directory,
		Store:   db.Get(),
		Settings: func() types.GlobalSettings {
			current, _ := daemonServices.Settings.Current()
			return current
		},
		Logger: daemonServices.Logger,
		Changed: func(string) {
			probed, err := presence.ProbeAllProcesses(ctx, db.Get())
			if err != nil {
				warnOf(daemonServices.Logger, "presence.probe-failed", err)
				return
			}
			if probed {
				capacity.ForgetCapacity(directory)
			}
		},
		Events: func(host types.LinkedHost, event types.NotifyEvent) {
			if err := server.ApplyHostEvent(ctx, state, host, event, time.Now()); err != nil {
				warnOf(daemonServices.Logger, "host.event-failed", err)
			}
		},
		Agents: func(host types.LinkedHost, rows []proto.StatusRow, askedAt int64) {
			if err := server.ReconcileHostAgents(ctx, state, host, rows, askedAt, time.Now()); err != nil {
				warnOf(daemonServices.Logger, "host.agents-failed", err)
			}
		},
	})

	if asMain {
		crashes := make(chan os.Signal, 1)
		signal.Notify(crashes, syscall.SIGABRT)
		go func() {
			for range crashes {
				logFatalAndExit(state, "uncaught exception", "aborted")
			}
		}()
	}
	db.Get().ReportWriteFailures(func(err error) {
		state.Services.Logger.Error("store.write-failed", orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
	})
	presence.ReportHistoryFailures(func(err error) {
		state.Services.Logger.Error("history.append-failed", orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
	})
	db.Get().OnRunUpserted(func(upserted *store.Store, record proto.RunRecord) {
		if err := servercouncil.ScoreFinishedRun(ctx, directory, upserted, record, time.Now()); err != nil {
			warnOf(state.Services.Logger, "council.score-failed", err)
		}
	})
	backends.ObserveToolExec(func(exec types.ToolExecRecord) {
		fields := orchlog.Fields(map[string]any{"binary": exec.Binary, "args": strings.Join(exec.Args, " "), "attempt": exec.Attempt, "ok": exec.OK, "elapsedMs": exec.ElapsedMs})
		current, _ := state.Services.Settings.Current()
		if exec.ElapsedMs >= current.Logging.SlowToolMS {
			state.Services.Logger.Warn("tool.slow", fields, nil)
		} else {
			state.Services.Logger.Debug("tool.exec", fields, nil)
		}
	})
	db.Get().ReportDrains(func(drain store.DrainRecord) {
		state.Services.Logger.Trace("store.drained", orchlog.Fields(map[string]any{"rows": drain.Rows, "batched": drain.Batched, "elapsedMs": drain.ElapsedMs}), nil)
	})
	if err := validateDaemonLaunch(state); err != nil {
		return nil, err
	}
	claimed, err := claimDaemonOwnership(ctx, state)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return state, nil
	}

	current, err := daemonServices.Settings.Current()
	if err != nil {
		return nil, errors.Join(err, releaseOwnership(directory))
	}
	daemonServices.Logger.SetLevel(levelFor(current.Logging.Level))
	handlerTable, err := table.RpcHandlers(state)
	if err != nil {
		return nil, errors.Join(err, releaseOwnership(directory))
	}
	tcpPort := current.Daemon.TCPPort
	rpcServer, err := server.StartRpcServer(ctx, state, handlerTable, types.RpcServerOptions{
		HoldsDaemonLock: true,
		Logger:          daemonServices.Logger,
		SubscriberQueueBytes: func() int64 {
			now, _ := daemonServices.Settings.Current()
			return now.Daemon.SubscriberQueueBytes
		},
		Monitor: func() types.OrchSettingsMonitor {
			now, _ := daemonServices.Settings.Current()
			return now.Monitor
		},
		TcpPort: &tcpPort,
		OnTcpError: func(err error, port int64) {
			state.Services.Logger.Error("daemon.tcp-listener-failed", orchlog.Fields(map[string]any{"port": port, "error": util.ErrorMessage(err)}), nil)
		},
		OnBridgeAttached: func(key string) {
			go func() {
				if err := server.RedeliverOpenRows(ctx, state, key, handlers.OutboxDeps(state)); err != nil {
					state.Services.Logger.Error("outbox.redeliver-failed", orchlog.Fields(map[string]any{"target": key, "error": util.ErrorMessage(err)}), nil)
				}
			}()
			state.Wake.Wake()
		},
	})
	if err != nil {
		return nil, errors.Join(err, releaseOwnership(directory))
	}
	state.Mu.Lock()
	state.Server = rpcServer
	state.Mu.Unlock()

	// A link dies with the orchd that held it: the last instant each was seen is when it ended.
	if err := db.Get().CloseOrphanedHostLinks(ctx); err != nil {
		return nil, err
	}
	// A caller on a linked host proves its process over that host's link.
	processplace.SetLinkedProcessProbe(func(host proto.HostId, process proto.HostedProcess) (bool, error) {
		linked, err := db.Get().LinkedHosts(ctx)
		if err != nil {
			return false, err
		}
		found, ok := linked[host]
		if !ok {
			return false, fmt.Errorf("host %s is not linked", host)
		}
		return state.Hosts.ProcessIsLive(ctx, types.LinkedHost{ID: types.HostId(found.ID), Name: found.Name}, process)
	})
	// Follow every host that runs an agent this one asked for, from the moment orchd starts.
	if err := state.Hosts.Follow(ctx); err != nil {
		return nil, err
	}

	// orchd gates every spawn on the catalogues; reading them at boot keeps that gate off the
	// harness binaries, and re-stamps whatever went stale while no daemon was running.
	adapters.WarmAdapterCatalogues(workCtx, state.Services.Models, root, db.Get())

	// Each subsystem that holds something a setting shaped is told of the change and applies it at
	// once. The rest read the handler's held state when they act.
	settingsHandler := daemonServices.SettingsHandler
	settingsHandler.Subscribe(func(change types.SettingsChange) {
		fields := map[string]any{}
		if change.Kind == types.SettingsChangeProject {
			fields["project"] = change.Directory
		}
		state.Services.Logger.Info("config.reloaded", orchlog.Fields(fields), nil)
	})
	settingsHandler.Subscribe(func(types.SettingsChange) { capacity.ForgetCapacity(directory) })
	settingsHandler.Subscribe(func(change types.SettingsChange) {
		if change.Kind != types.SettingsChangeGlobal {
			return
		}
		current, err := daemonServices.Settings.Current()
		if err != nil {
			warnOf(state.Services.Logger, "config.warning", err)
			return
		}
		state.Hosts.Reconcile(current)
	})
	settingsHandler.Subscribe(func(change types.SettingsChange) {
		if change.Kind != types.SettingsChangeGlobal {
			return
		}
		current, err := daemonServices.Settings.Current()
		if err != nil {
			warnOf(state.Services.Logger, "config.warning", err)
			return
		}
		daemonServices.Logger.SetLevel(levelFor(current.Logging.Level))
	})
	// A model settings change reaches the next spawn, never a running agent: re-asking the harnesses
	// is what lets a newly named model be offered and admitted.
	installed, err := daemonServices.Settings.CurrentOrNull()
	if err != nil {
		return nil, err
	}
	modelChoices := modelChoicesOf(nil)
	if installed != nil {
		forProjects, err := daemonServices.SettingsFor(nil)
		if err != nil {
			return nil, err
		}
		modelChoices = modelChoicesOf(&forProjects.Settings)
	}
	settingsHandler.Subscribe(func(change types.SettingsChange) {
		if change.Kind != types.SettingsChangeGlobal {
			return
		}
		forProjects, err := daemonServices.SettingsFor(nil)
		if err != nil {
			warnOf(state.Services.Logger, "config.warning", err)
			return
		}
		nextChoices := modelChoicesOf(&forProjects.Settings)
		if nextChoices == modelChoices {
			return
		}
		modelChoices = nextChoices
		go func() {
			if err := adapters.RefreshAdapterCatalogues(workCtx, state.Services.Models, root, db.Get()); err != nil {
				state.Services.Logger.Warn("models.refresh-failed", orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
			}
		}()
	})
	if err := settingsHandler.FollowGlobal(); err != nil {
		return nil, err
	}

	paintPane := server.CreatePanePainter(ctx, directory, db.Get())
	publishPresenceEvent := func(event proto.NotifyEvent) {
		fields, err := presenceEventOf(event)
		if err != nil {
			warnOf(state.Services.Logger, "event.unreadable", err)
			return
		}
		published := event
		// The agent no longer paints its own pane: its bundle carries no plexer.
		if shared.IsAgentId(fields.Key) {
			var paint *types.PaneStatusSnapshot
			switch fields.Type {
			case "transition", "asking":
				cost := 0.0
				if fields.Cost != nil {
					cost = *fields.Cost
				}
				paint = &types.PaneStatusSnapshot{State: fields.NewState, Task: fields.Task, Cost: cost}
			case "closed":
				paint = &types.PaneStatusSnapshot{State: "closed", Cost: 0}
			}
			if paint != nil {
				if err := paintPane(fields.Key, *paint); err != nil {
					warnOf(state.Services.Logger, "pane.paint-failed", err)
				}
			}
		}
		// An agent whose process is gone lets go of the session orchd held for it, and of the server
		// that session borrowed.
		if fields.Type == "transition" && fields.NewState == "exited" {
			key := fields.Key
			go func() {
				if err := server.EndSessionAgent(ctx, key); err != nil {
					state.Services.Logger.Warn("held-session.end-failed", orchlog.Fields(map[string]any{"message": util.ErrorMessage(err)}), &types.LogContext{AgentID: &key})
				}
			}()
		}
		server.PublishFromOrchd(state, published)
		state.Wake.Wake()
	}
	// A settings file that does not read stops the start here, before any loop reads it.
	if _, err := daemonServices.Settings.Current(); err != nil {
		settingsHandler.Stop()
		return nil, err
	}
	tick := server.StartLivenessTick(ctx, directory, db, capacity, func() int64 {
		current, _ := daemonServices.Settings.Current()
		return current.Daemon.LivenessPollMS
	}, publishPresenceEvent, daemonServices.Logger, func() int64 {
		now, _ := daemonServices.Settings.Current()
		return now.Retention.EndedAgentRowsMS
	})
	state.Mu.Lock()
	state.LivenessTick = tick
	state.WorkLoopRunning = true
	state.Mu.Unlock()
	continuous := true
	finished := make(chan struct{})
	state.WorkLoop = finished
	go func() {
		defer close(finished)
		err := server.RunWorkLoop(state.Work, state, types.WorkOptions{
			OrchDir: directory,
			Wake:    wakeSignal{wake},
			TickMs: func() int64 {
				current, _ := daemonServices.Settings.Current()
				return current.Daemon.WorkTickMS
			},
			Signal:      state.Work,
			Continuous:  &continuous,
			Settings:    daemonServices.Settings,
			SettingsFor: daemonServices.SettingsFor,
			Deliver: func(key, text, id string) (types.DeliveryAck, error) {
				return handlers.DeliverTaskPrompt(ctx, state, key, text, id)
			},
			OnEvent: func(event types.NotifyEvent) { server.PublishFromOrchd(state, event) },
			Logger:  daemonServices.Logger,
		})
		state.Mu.Lock()
		state.WorkLoopRunning = false
		state.Mu.Unlock()
		if err != nil && state.Work.Err() == nil {
			if asMain {
				logFatalAndExit(state, "unhandled rejection", err)
				return
			}
			state.Services.Logger.Error("work-loop.failed", orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
		}
	}()

	// The outbox drains when something changes: a write enters it, or an agent's status or link does.
	go runOutboxLoop(state.Work, state)

	stops := make(chan os.Signal, 1)
	signal.Notify(stops, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		received := <-stops
		name := "SIGTERM"
		if received == syscall.SIGINT {
			name = "SIGINT"
		}
		shutDown(ctx, state, name)
	}()
	transport := "unknown"
	var tcp any
	if state.Server != nil {
		transport = state.Server.Transport()
		if endpoint := state.Server.TcpEndpoint(); endpoint != nil {
			tcp = *endpoint
		}
	}
	state.Services.Logger.Info("daemon.started", orchlog.Fields(map[string]any{"pid": os.Getpid(), "hash": state.Boot.CodeHash, "transport": transport, "tcp": tcp}), nil)
	return state, nil
}

// invokedAsMain is whether this process was started as the daemon itself: its executable is the
// one named on the command line.
func invokedAsMain() bool {
	if len(os.Args) < 1 || os.Args[0] == "" {
		return false
	}
	executable, err := os.Executable()
	if err != nil {
		return false
	}
	named, err := filepath.EvalSymlinks(os.Args[0])
	if err != nil {
		return false
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return false
	}
	return named == resolved
}

// RunMain starts the daemon when this process was started as the daemon, and then blocks until it
// is stopped.
func RunMain(ctx context.Context) error {
	if !invokedAsMain() {
		return nil
	}
	state, err := StartDaemon(ctx, true)
	if err != nil {
		return err
	}
	if state.Server == nil {
		return nil
	}
	<-ctx.Done()
	return nil
}
