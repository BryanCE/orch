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
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	proto "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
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

func shutDown(ctx context.Context, state *server.DaemonState, reason string) {
	directory := state.Directory
	state.Services.Logger.Info("daemon.stopping", fieldsOf(map[string]any{"reason": reason}), nil)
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
	server.EndHeldAgents(ctx, state, fmt.Sprintf("stopped (%s)", reason))
	server.EndSessionAgents(ctx)
	state.Held.KillAll()
	state.StopWork()
	if state.WorkLoop != nil {
		<-state.WorkLoop
	}
	if state.Server != nil {
		_ = state.Server.Close()
	}
	presence.FlushHistory()
	_ = state.Store.Close()
	ownership := server.DefaultOwnershipDeps()
	ownership.ReleaseDaemonLock(directory)
	ownership.ReleaseDaemonRegistration()
	state.Services.Logger.Info("daemon.stopped", fieldsOf(map[string]any{"pid": os.Getpid()}), nil)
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
	answers, err := server.SocketAnswers(ctx, directory)
	if err != nil {
		return false, err
	}
	ownership := server.DefaultOwnershipDeps()
	registration := ownership.AcquireDaemonRegistration(directory)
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
	if ownership.AcquireDaemonLock(directory, func() bool { return answers }) {
		return true, nil
	}
	ownership.ReleaseDaemonRegistration()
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

// StartDaemon boots orchd and returns its state. A daemon that another holds, or that is refused its
// claim, comes back with nothing started. asMain is whether this process is the daemon itself: only
// then do crashes end the process.
func StartDaemon(ctx context.Context, asMain bool) (*server.DaemonState, error) {
	clientServices, err := services.CreateServices(ctx, services.Options{Proc: "orchd"})
	if err != nil {
		return nil, err
	}
	models := adapters.CreateModelCatalogue(clientServices.OrchDir, clientServices.Logger)
	daemonServices := types.DaemonServices{
		Services:    clientServices,
		SettingsFor: settings.SettingsForProjects(clientServices.Settings),
		Models:      models,
	}
	directory := daemonServices.OrchDir
	db, err := store.OpenHandle(ctx, directory, storeBusyTimeout)
	if err != nil {
		return nil, err
	}
	held := server.NewPtyHold(pty.NodePtyProvider(), pty.HeldScreens, func() types.HeldPtySettings {
		current, _ := daemonServices.Settings.Current()
		return current.Pty
	}, func(key string, exit types.PtyExit, screen string) {
		fields := fieldsOf(map[string]any{"exitCode": exit.ExitCode, "signal": exit.Signal, "screen": screen})
		context := &types.LogContext{AgentID: key}
		if exit.ExitCode == 0 {
			daemonServices.Logger.Info("held.exit", fields, context)
		} else {
			daemonServices.Logger.Warn("held.exit", fields, context)
		}
	})
	// A reset, reload or answer typed into a held agent reaches its PTY through the held backend.
	registry.BindHeldPtys(held)

	workCtx, stopWork := context.WithCancel(context.Background())
	state := &server.DaemonState{
		Boot:      server.BootState(),
		Services:  daemonServices,
		Directory: directory,
		Store:     db,
		Work:      workCtx,
		StopWork:  stopWork,
		Wake:      server.NewWakeSignal(),
		Held:      held,
		Pipes:     pty.NodePipes(),
	}
	state.Receipts = server.NewReceipts(func() time.Duration {
		current, _ := daemonServices.Settings.Current()
		return time.Duration(current.Links.ReceiptTtlMs) * time.Millisecond
	})
	hosts, err := link.NewHostLinks(ctx, link.HostLinkDeps{
		OrchDir: directory,
		Store:   db,
		Settings: func() types.InstallSettings {
			current, _ := daemonServices.Settings.Current()
			return current
		},
		Logger:  daemonServices.Logger,
		Changed: func(string) {
			if presence.ProbeAllProcesses(ctx, directory) {
				server.ForgetCapacity(directory)
			}
		},
		Events: func(host string, event proto.HostEvent) { server.ApplyHostEvent(ctx, state, host, event) },
		Agents: func(host string, rows []proto.AgentRow, askedAt int64) {
			server.ReconcileHostAgents(ctx, state, host, rows, askedAt)
		},
	})
	if err != nil {
		return nil, err
	}
	state.Hosts = hosts

	if asMain {
		crashes := make(chan os.Signal, 1)
		signal.Notify(crashes, syscall.SIGABRT)
		go func() {
			for range crashes {
				logFatalAndExit(state, "uncaught exception", "aborted")
			}
		}()
	}
	db.Store().ReportWriteFailures(func(err error) {
		state.Services.Logger.Error("store.write-failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
	})
	presence.ReportHistoryFailures(func(err error) {
		state.Services.Logger.Error("history.append-failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
	})
	db.Store().OnRunUpserted(council.ScoreFinishedRun)
	backends.ObserveToolExec(func(exec backends.ToolExec) {
		fields := fieldsOf(map[string]any{"binary": exec.Binary, "args": exec.Args, "attempt": exec.Attempt, "ok": exec.Ok, "elapsedMs": exec.ElapsedMs})
		current, _ := state.Services.Settings.Current()
		if exec.ElapsedMs >= current.Logging.SlowToolMs {
			state.Services.Logger.Warn("tool.slow", fields, nil)
		} else {
			state.Services.Logger.Debug("tool.exec", fields, nil)
		}
	})
	db.Store().ReportDrains(func(drain store.DrainRecord) {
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

	ownership := server.DefaultOwnershipDeps()
	current, err := daemonServices.Settings.Current()
	if err != nil {
		ownership.ReleaseDaemonLock(directory)
		ownership.ReleaseDaemonRegistration()
		return nil, err
	}
	daemonServices.Logger.SetLevel(settings.LogLevelFor(current))
	rpcServer, err := server.StartRpcServer(ctx, directory, handlers.RpcHandlers(state), server.RpcOptions{
		HoldsDaemonLock: true,
		Logger:          daemonServices.Logger,
		SubscriberQueueBytes: func() int64 {
			now, _ := daemonServices.Settings.Current()
			return now.Daemon.SubscriberQueueBytes
		},
		Monitor: func() types.MonitorSettings {
			now, _ := daemonServices.Settings.Current()
			return now.Monitor
		},
		TCPPort: current.Daemon.TcpPort,
		OnTCPError: func(err error, port int) {
			state.Services.Logger.Error("daemon.tcp-listener-failed", fieldsOf(map[string]any{"port": port, "error": util.ErrorMessage(err)}), nil)
		},
		OnBridgeAttached: func(key string) {
			go func() {
				if err := server.RedeliverOpenRows(ctx, directory, key, handlers.OutboxDeps(state)); err != nil {
					state.Services.Logger.Error("outbox.redeliver-failed", fieldsOf(map[string]any{"target": key, "error": util.ErrorMessage(err)}), nil)
				}
			}()
			state.Wake.Wake()
		},
	})
	if err != nil {
		ownership.ReleaseDaemonLock(directory)
		ownership.ReleaseDaemonRegistration()
		return nil, err
	}
	state.Server = rpcServer

	// A link dies with the orchd that held it: the last instant each was seen is when it ended.
	if err := db.Store().CloseOrphanedHostLinks(ctx); err != nil {
		return nil, err
	}
	// A caller on a linked host proves its process over that host's link.
	link.SetLinkedProcessProbe(state.Hosts.ProcessIsLive)
	// Follow every host that runs an agent this one asked for, from the moment orchd starts.
	state.Hosts.Follow(ctx)

	// orchd gates every spawn on the catalogues; reading them at boot keeps that gate off the
	// harness binaries, and re-stamps whatever went stale while no daemon was running.
	adapters.WarmAdapterCatalogues(ctx, state.Services.Models)

	settingsLoaded := false
	modelChoices := modelChoicesOf(&current)
	changes := make(chan struct{}, 1)
	pollCtx, stopPoll := context.WithCancel(context.Background())
	go pollSettingsFile(pollCtx, string(daemonServices.Settings.File()), changes)
	state.SettingsWatch = settings.WatchSettings(string(daemonServices.Settings.File()), settings.SettingsWatchOptions[types.OrchSettings]{
		Debounce: settingsDebounce,
		Load: func() (types.OrchSettings, error) {
			next, err := daemonServices.Settings.Reload()
			if err != nil {
				return types.OrchSettings{}, err
			}
			if next == nil {
				return types.OrchSettings{}, errors.New(settings.AbsentSettingsMessage(string(daemonServices.Settings.File())))
			}
			return *next, nil
		},
		OnChange: func(next types.OrchSettings) {
			server.ForgetCapacity(directory)
			state.Hosts.Reconcile(next)
			daemonServices.Logger.SetLevel(settings.LogLevelFor(next))
			if settingsLoaded {
				state.Services.Logger.Info("config.reloaded", nil, nil)
			}
			// A model settings change reaches the next spawn, never a running agent: re-asking the
			// harnesses is what lets a newly named model be offered and admitted.
			forProjects := daemonServices.SettingsFor(nil).Settings
			nextChoices := modelChoicesOf(&forProjects)
			if settingsLoaded && nextChoices != modelChoices {
				go func() {
					if err := adapters.RefreshAdapterCatalogues(ctx, state.Services.Models); err != nil {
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

	paintPane := server.CreatePanePainter(directory)
	publishPresenceEvent := func(event proto.NotifyEvent) {
		// The agent no longer paints its own pane: its bundle carries no plexer.
		if shared.IsAgentID(event.Key) {
			switch event.Type {
			case "transition", "asking":
				paint := server.PanePaint{State: event.NewState, Cost: event.Cost}
				paint.Task = event.Task
				paintPane(event.Key, paint)
			case "closed":
				paintPane(event.Key, server.PanePaint{State: "closed", Cost: 0})
			}
		}
		// An agent whose process is gone lets go of the session orchd held for it, and of the server
		// that session borrowed.
		if event.Type == "transition" && event.NewState == "exited" {
			go func() {
				if err := server.EndSessionAgent(ctx, event.Key); err != nil {
					state.Services.Logger.Warn("held-session.end-failed", fieldsOf(map[string]any{"message": util.ErrorMessage(err)}), &types.LogContext{AgentID: event.Key})
				}
			}()
		}
		server.PublishFromOrchd(ctx, state, event)
		state.Wake.Wake()
	}
	daemonSettings, _ := daemonServices.Settings.Current()
	state.LivenessTick = server.StartLivenessTick(directory, time.Duration(daemonSettings.Daemon.LivenessPollMs)*time.Millisecond, publishPresenceEvent, daemonServices.Logger, func() int64 {
		now, _ := daemonServices.Settings.Current()
		return now.Retention.EndedAgentRowsMs
	})
	logging := daemonSettings.Logging
	state.LoopWatchdog = server.StartLoopWatchdog(daemonServices.Logger, logging.StallMs, logging.StallPollMs)
	state.WorkLoopRunning = true
	loop := server.RunWorkLoop(server.WorkLoopOptions{
		OrchDir:     directory,
		Wake:        state.Wake,
		Tick:        time.Duration(daemonSettings.Daemon.WorkTickMs) * time.Millisecond,
		Settings:    daemonServices.Settings,
		SettingsFor: func(dir *string) types.ProjectSettings { return daemonServices.SettingsFor(dir) },
		Deliver: func(key, text, id string) error {
			return handlers.DeliverTaskPrompt(ctx, state, key, text, id)
		},
		Context:    state.Work,
		Continuous: true,
		Logger:     daemonServices.Logger,
		OnEvent:    func(event proto.NotifyEvent) { server.PublishFromOrchd(ctx, state, event) },
	})
	finished := make(chan struct{})
	go func() {
		<-loop
		state.WorkLoopRunning = false
		close(finished)
	}()
	state.WorkLoop = finished

	// The outbox drains on orchd's OWN clock. Piggy-backing it on `acceptWrite` meant a queued
	// write was only ever retried when some other caller dispatched, and that caller then waited
	// out the whole backlog before its own write went.
	drain := time.NewTicker(time.Duration(daemonSettings.Daemon.OutboxDrainMs) * time.Millisecond)
	state.OutboxDrain = drain
	go func() {
		for range drain.C {
			if err := server.DrainOutbox(ctx, directory, handlers.OutboxDeps(state)); err != nil {
				state.Services.Logger.Error("outbox.drain-failed", fieldsOf(map[string]any{"error": util.ErrorMessage(err)}), nil)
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
		if endpoint := state.Server.TCPEndpoint(); endpoint != "" {
			tcp = endpoint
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
