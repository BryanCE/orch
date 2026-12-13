package orchd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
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
	// settingsDebounce is how long the settings watch waits after a change before it reloads, the
	// default of watchSettings.
	settingsDebounce = 250 * time.Millisecond
	// settingsPoll is how often the settings file is looked at for a change, the default of
	// watchSettings.
	settingsPoll = 5 * time.Second
)

// exit ends the process. Tests swap it.
var exit = os.Exit

// fieldsOf is a log line's fields.
func fieldsOf(fields map[string]any) map[string]types.LogValue {
	out := make(map[string]types.LogValue, len(fields))
	for key, value := range fields {
		encoded, err := json.Marshal(value)
		if err != nil {
			encoded = []byte(`null`)
		}
		out[key] = types.LogValue(encoded)
	}
	return out
}

func logFatalAndExit(state *server.DaemonState, kind string, failure any) {
	state.FatalLogged = true
	message := fmt.Sprint(failure)
	if err, ok := failure.(error); ok {
		message = util.ErrorMessage(err)
	}
	state.Services.Logger.Error("daemon.crashed", fieldsOf(map[string]any{"kind": kind, "message": message, "trace": string(debug.Stack())}), nil)
	exit(1)
}

// warnOf logs a failure that stops one step and not the daemon.
func warnOf(logger types.Logger, event string, err error) {
	logger.Warn(event, fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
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

func shutDown(ctx context.Context, state *server.DaemonState, reason string) {
	directory := state.Directory
	logger := state.Services.Logger
	logger.Info("daemon.stopping", fieldsOf(map[string]any{"reason": reason}), nil)
	if state.OutboxDrain != nil {
		state.OutboxDrain.Stop()
	}
	if state.LivenessTick != nil {
		state.LivenessTick.Stop()
	}
	if state.LoopWatchdog != nil {
		state.LoopWatchdog.Stop()
	}
	if state.SettingsWatch != nil {
		state.SettingsWatch.Stop()
	}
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
	_ = state.Store.Close()
	if err := releaseOwnership(directory); err != nil {
		warnOf(logger, "daemon.release-failed", err)
	}
	logger.Info("daemon.stopped", fieldsOf(map[string]any{"pid": os.Getpid()}), nil)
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
		state.Services.Logger.Warn("daemon.refused", fieldsOf(fields), nil)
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
	state.Services.Logger.Warn("daemon.refused", fieldsOf(map[string]any{"reason": "backing store lock"}), nil)
	return false, nil
}

// validateDaemonLaunch rejects a malformed launch credential before trying to claim the daemon.
func validateDaemonLaunch(state *server.DaemonState) error {
	credential := launch.ReadLaunchCredential(os.Getenv)
	if credential.Kind != launch.LaunchMalformed {
		return nil
	}
	state.Services.Logger.Error("launch.invalid-key", fieldsOf(map[string]any{"value": credential.Value}), nil)
	quoted, _ := json.Marshal(credential.Value)
	return fmt.Errorf("%s is set but is not an agent id: %s", proto.LaunchEnv, quoted)
}

// pollSettingsFile signals changes whenever the settings file's modification time or size moves,
// every settingsPoll, until ctx ends.
func pollSettingsFile(ctx context.Context, file string, changes chan<- struct{}) {
	type stamp struct {
		modified time.Time
		size     int64
		present  bool
	}
	read := func() stamp {
		info, err := os.Stat(file)
		if err != nil {
			return stamp{}
		}
		return stamp{modified: info.ModTime(), size: info.Size(), present: true}
	}
	seen := read()
	ticker := time.NewTicker(settingsPoll)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := read()
			if now != seen {
				seen = now
				select {
				case changes <- struct{}{}:
				default:
				}
			}
		}
	}
}

// daemonPackageRoot is the installed package directory above the running executable.
func daemonPackageRoot() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", err
	}
	return util.PackageRoot(resolved)
}

// presenceEvent is the part of a notification event the pane painting reads.
type presenceEvent struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	NewState string   `json:"newState"`
	Cost     *float64 `json:"cost"`
	Task     *string  `json:"task"`
}

// StartDaemon boots orchd and returns its state. A daemon that another holds, or that is refused its
// claim, comes back with nothing started. asMain is whether this process is the daemon itself: only
// then do crashes end the process.
func StartDaemon(ctx context.Context, asMain bool) (*server.DaemonState, error) {
	proc := types.LogProcOrchd
	clientServices := services.CreateServices(services.ServicesOptions{Proc: &proc})
	directory := clientServices.OrchDir
	root, err := daemonPackageRoot()
	if err != nil {
		return nil, err
	}
	db, err := store.OpenHandle(ctx, string(directory), storeBusyTimeout)
	if err != nil {
		return nil, err
	}
	hostOS := string(clientServices.Host.Os)
	models := adapters.CreateModelCatalogue(ctx, directory, adapters.CatalogueDependencies{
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
	daemonServices := types.DaemonServices{
		OrchDir:     clientServices.OrchDir,
		Logger:      clientServices.Logger,
		Host:        clientServices.Host,
		Settings:    installSettingsManager{clientServices.Settings},
		SettingsFor: settings.SettingsForProjects(clientServices.Settings),
		Models:      models,
	}
	held := server.NewPtyHold(pty.NodePtyProvider(), pty.HeldScreens, func() types.HeldPtySettings {
		current, err := daemonServices.Settings.Current()
		if err != nil {
			warnOf(daemonServices.Logger, "settings.read-failed", err)
		}
		return types.HeldPtySettings(current.Pty)
	}, func(key string, ended types.PtyExit, screen string) {
		fields := fieldsOf(map[string]any{"exitCode": ended.ExitCode, "signal": ended.Signal, "screen": screen})
		logContext := &types.LogContext{AgentID: &key}
		if ended.ExitCode == 0 {
			daemonServices.Logger.Info("held.exit", fields, logContext)
		} else {
			daemonServices.Logger.Warn("held.exit", fields, logContext)
		}
	})
	// A reset, reload or answer typed into a held agent reaches its PTY through the held backend.
	registry.BindHeldPtys(held)

	boot, err := server.BootState(os.Getenv, client.DaemonEntrypoint(os.Getenv, root), time.Now())
	if err != nil {
		return nil, err
	}
	workCtx, stopWork := context.WithCancel(context.Background())
	wake := server.CreateWakeSignal()
	state := &server.DaemonState{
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
		Questions: server.NewQuestionWaiters(),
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
		Settings: func() types.InstallSettings {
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
			converted, err := reshape[proto.NotifyEvent](event)
			if err != nil {
				warnOf(daemonServices.Logger, "host.event-unreadable", err)
				return
			}
			if err := server.ApplyHostEvent(ctx, state, host, converted, time.Now()); err != nil {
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
		state.Services.Logger.Error("store.write-failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
	})
	presence.ReportHistoryFailures(func(err error) {
		state.Services.Logger.Error("history.append-failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
	})
	db.Get().OnRunUpserted(func(upserted *store.Store, record proto.RunRecord) {
		if err := servercouncil.ScoreFinishedRun(ctx, directory, upserted, record, time.Now()); err != nil {
			warnOf(state.Services.Logger, "council.score-failed", err)
		}
	})
	backends.ObserveToolExec(func(exec types.ToolExecRecord) {
		fields := fieldsOf(map[string]any{"binary": exec.Binary, "args": strings.Join(exec.Args, " "), "attempt": exec.Attempt, "ok": exec.OK, "elapsedMs": exec.ElapsedMs})
		current, _ := state.Services.Settings.Current()
		if exec.ElapsedMs >= current.Logging.SlowToolMS {
			state.Services.Logger.Warn("tool.slow", fields, nil)
		} else {
			state.Services.Logger.Debug("tool.exec", fields, nil)
		}
	})
	db.Get().ReportDrains(func(drain store.DrainRecord) {
		state.Services.Logger.Trace("store.drained", fieldsOf(map[string]any{"rows": drain.Rows, "batched": drain.Batched, "elapsedMs": drain.ElapsedMs}), nil)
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
	rpcServer, err := server.StartRpcServer(ctx, directory, db.Get(), handlerTable, types.RpcServerOptions{
		HoldsDaemonLock: true,
		Logger:          daemonServices.Logger,
		SubscriberQueueBytes: func() int64 {
			now, _ := daemonServices.Settings.Current()
			return now.Daemon.SubscriberQueueBytes
		},
		Monitor: func() types.MonitorSettings {
			now, _ := daemonServices.Settings.Current()
			return types.MonitorSettings{On: len(now.Monitor.On) > 0, SummaryChars: now.Monitor.SummaryChars}
		},
		TcpPort: &tcpPort,
		OnTcpError: func(err error, port int64) {
			state.Services.Logger.Error("daemon.tcp-listener-failed", fieldsOf(map[string]any{"port": port, "error": util.ErrorMessage(err)}), nil)
		},
		OnBridgeAttached: func(key string) {
			go func() {
				if err := server.RedeliverOpenRows(ctx, state, key, handlers.OutboxDeps(state)); err != nil {
					state.Services.Logger.Error("outbox.redeliver-failed", fieldsOf(map[string]any{"target": key, "error": util.ErrorMessage(err)}), nil)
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
	adapters.WarmAdapterCatalogues(ctx, state.Services.Models, root, db.Get())

	settingsLoaded := false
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
	changes := make(chan struct{}, 1)
	pollCtx, stopPoll := context.WithCancel(context.Background())
	go pollSettingsFile(pollCtx, string(daemonServices.Settings.File()), changes)
	watch, err := settings.WatchSettings(daemonServices.Settings.File(), settings.SettingsWatchOptions[types.InstallSettings]{
		Debounce: settingsDebounce,
		Load: func() (types.InstallSettings, error) {
			next, err := daemonServices.Settings.Reload()
			if err != nil {
				return types.InstallSettings{}, err
			}
			if next == nil {
				return types.InstallSettings{}, errors.New(settings.AbsentSettingsMessage(string(daemonServices.Settings.File())))
			}
			return *next, nil
		},
		OnChange: func(next types.InstallSettings) {
			capacity.ForgetCapacity(directory)
			state.Hosts.Reconcile(next)
			daemonServices.Logger.SetLevel(levelFor(next.Logging.Level))
			if settingsLoaded {
				state.Services.Logger.Info("config.reloaded", nil, nil)
			}
			// A model settings change reaches the next spawn, never a running agent: re-asking the
			// harnesses is what lets a newly named model be offered and admitted.
			forProjects, err := daemonServices.SettingsFor(nil)
			if err != nil {
				state.Services.Logger.Warn("config.warning", fieldsOf(map[string]any{"message": util.ErrorMessage(err)}), nil)
				settingsLoaded = true
				return
			}
			nextChoices := modelChoicesOf(&forProjects.Settings)
			if settingsLoaded && nextChoices != modelChoices {
				go func() {
					if err := adapters.RefreshAdapterCatalogues(ctx, state.Services.Models, root, db.Get()); err != nil {
						state.Services.Logger.Warn("models.refresh-failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
					}
				}()
			}
			modelChoices = nextChoices
			settingsLoaded = true
		},
		OnWarn: func(message string) {
			state.Services.Logger.Warn("config.warning", fieldsOf(map[string]any{"message": message}), nil)
		},
	}, changes)
	if err != nil {
		stopPoll()
		return nil, err
	}
	state.Mu.Lock()
	state.SettingsWatch = watch
	state.Mu.Unlock()

	paintPane := server.CreatePanePainter(ctx, directory, db.Get())
	publishPresenceEvent := func(event proto.NotifyEvent) {
		fields, err := reshape[presenceEvent](event)
		if err != nil {
			warnOf(state.Services.Logger, "event.unreadable", err)
			return
		}
		published, err := reshape[types.NotifyEvent](event)
		if err != nil {
			warnOf(state.Services.Logger, "event.unreadable", err)
			return
		}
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
					state.Services.Logger.Warn("held-session.end-failed", fieldsOf(map[string]any{"message": util.ErrorMessage(err)}), &types.LogContext{AgentID: &key})
				}
			}()
		}
		server.PublishFromOrchd(state, published)
		state.Wake.Wake()
	}
	daemonSettings, err := daemonServices.Settings.Current()
	if err != nil {
		return nil, err
	}
	tick := server.StartLivenessTick(ctx, directory, db, capacity, daemonSettings.Daemon.LivenessPollMS, publishPresenceEvent, daemonServices.Logger, func() int64 {
		now, _ := daemonServices.Settings.Current()
		return now.Retention.EndedAgentRowsMS
	})
	logging := daemonSettings.Logging
	watchdog := server.StartLoopWatchdog(daemonServices.Logger, logging.StallMS, logging.StallPollMS)
	state.Mu.Lock()
	state.LivenessTick = tick
	state.LoopWatchdog = watchdog
	state.WorkLoopRunning = true
	state.Mu.Unlock()
	continuous := true
	finished := make(chan struct{})
	state.WorkLoop = finished
	go func() {
		defer close(finished)
		err := server.RunWorkLoop(state.Work, state, types.WorkOptions{
			OrchDir:     directory,
			Wake:        wakeSignal{wake},
			TickMs:      daemonSettings.Daemon.WorkTickMS,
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
			state.Services.Logger.Error("work-loop.failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
		}
	}()

	// The outbox drains on orchd's OWN clock. Piggy-backing it on `acceptWrite` meant a queued
	// write was only ever retried when some other caller dispatched, and that caller then waited
	// out the whole backlog before its own write went.
	drain := time.NewTicker(time.Duration(daemonSettings.Daemon.OutboxDrainMS) * time.Millisecond)
	state.Mu.Lock()
	state.OutboxDrain = drain
	state.Mu.Unlock()
	go func() {
		for {
			select {
			case <-state.Work.Done():
				return
			case <-drain.C:
				if _, err := server.DrainOutbox(ctx, state, handlers.OutboxDeps(state)); err != nil {
					state.Services.Logger.Error("outbox.drain-failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
				}
			}
		}
	}()

	stops := make(chan os.Signal, 1)
	signal.Notify(stops, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		received := <-stops
		stopPoll()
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
	state.Services.Logger.Info("daemon.started", fieldsOf(map[string]any{"pid": os.Getpid(), "hash": state.Boot.CodeHash, "transport": transport, "tcp": tcp}), nil)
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
