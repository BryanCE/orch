package orchd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	servercouncil "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/table"
	setup "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	proto "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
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

// logFatalAndExit logs the crash and ends the process through exit.
func logFatalAndExit(state *server.DaemonState, kind string, failure error, exit func(int)) {
	state.FatalLogged = true
	state.Services.Logger.Error("daemon.crashed", orchlog.Text("kind", kind), orchlog.Text("message", failure.Error()), orchlog.Text("trace", util.ErrorTrace(failure)))
	exit(1)
}

// warnOf logs a failure that stops one step and not the daemon.
func warnOf(logger types.Logger, event string, err error) {
	logger.Warn(event, orchlog.Text("error", err.Error()))
}

// releaseOwnership lets go of this store's daemon lock and the machine registration.
func releaseOwnership(directory types.OrchDir, probe processidentity.InstanceProbe) error {
	owner := server.NewDaemonOwner(probe)
	lockErr := server.ReleaseDaemonLock(directory)
	registrationErr := owner.ReleaseRegistration()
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
		seen := server.OutboxWakeCount(state.Wake)
		if _, err := handlers.Outbox(state).Drain(ctx); err != nil {
			logger.Error("outbox.drain-failed", orchlog.Text("error", err.Error()))
		}
		if ctx.Err() != nil {
			return
		}
		nowMs := types.Millis(state.Clock())
		wait := server.NoDeadline
		next, found, err := state.Store.Get().SelectNextOutboxAttempt(ctx, nowMs)
		if err != nil {
			logger.Error("outbox.drain-failed", orchlog.Text("error", err.Error()))
		} else if found {
			wait = time.Duration(next-nowMs) * time.Millisecond
		}
		if _, err := server.OutboxWaitSince(ctx, state.Wake, seen, wait); err != nil {
			return
		}
	}
}

// shutDown stops every part of orchd, then ends the process through exit.
func shutDown(ctx context.Context, state *server.DaemonState, reason string, exit func(int)) {
	directory := state.Directory
	logger := state.Services.Logger
	logger.Info("daemon.stopping", orchlog.Text("reason", reason))
	if state.LivenessTick != nil {
		state.LivenessTick.Stop()
	}
	state.Services.SettingsHandler.Stop()
	state.Hosts.CloseAll()
	// Stopping ends every agent whose PTY this orchd holds; `orch daemon stop` asked first.
	if err := server.EndHeldAgents(ctx, state, fmt.Sprintf("stopped (%s)", reason), state.Clock); err != nil {
		warnOf(logger, "held.end-failed", err)
	}
	if err := state.Sessions.EndAll(ctx); err != nil {
		warnOf(logger, "held-session.end-failed", err)
	}
	state.Held.KillAll()
	state.StopWork()
	if state.WorkLoop != nil {
		<-state.WorkLoop
	}
	if state.Server != nil {
		if err := state.Server.Close(); err != nil {
			warnOf(logger, "daemon.server-close-failed", err)
		}
	}
	state.Presence.FlushPresenceHistory()
	if err := state.Store.Close(); err != nil {
		warnOf(logger, "store.close-failed", err)
	}
	if err := releaseOwnership(directory, state.Probe); err != nil {
		warnOf(logger, "daemon.release-failed", err)
	}
	logger.Info("daemon.stopped", orchlog.Int("pid", int64(os.Getpid())))
	exit(0)
}

// modelChoicesOf is the model settings a harness catalogue answers for, as one comparable value.
func modelChoicesOf(current *types.OrchSettings) (string, error) {
	if current == nil {
		return "[null,null]", nil
	}
	defaults, err := json.Marshal(current.Defaults.Models)
	if err != nil {
		return "", fmt.Errorf("marshal default model choices: %w", err)
	}
	models, err := json.Marshal(current.Models)
	if err != nil {
		return "", fmt.Errorf("marshal model choices: %w", err)
	}
	encoded, err := json.Marshal([2]json.RawMessage{defaults, models})
	if err != nil {
		return "", fmt.Errorf("marshal model choice pair: %w", err)
	}
	return string(encoded), nil
}

// claimDaemonOwnership claims both the machine registration and this store's daemon lock, or
// reports refusal.
func claimDaemonOwnership(ctx context.Context, state *server.DaemonState) (bool, error) {
	directory := state.Directory
	answers := server.SocketAnswers(ctx, directory)
	owner := server.NewDaemonOwner(state.Probe)
	registration, err := owner.AcquireRegistration(directory)
	if err != nil {
		return false, err
	}
	if !registration.Acquired {
		live := registration.Registration
		// The refused daemon exits silently, so its log line is the only record of why.
		fields := []types.LogField{orchlog.Text("reason", "machine registration"), orchlog.Null("pid"), orchlog.Null("socket")}
		if live != nil {
			fields = []types.LogField{orchlog.Text("reason", client.DaemonStartRefusal(*live)), orchlog.Int("pid", live.Pid), orchlog.Text("socket", live.Socket)}
		}
		state.Services.Logger.Warn("daemon.refused", fields...)
		return false, nil
	}
	owner.SocketProbe = func(string) bool { return answers }
	locked, err := owner.AcquireLock(directory, state.Boot)
	if err != nil {
		return false, errors.Join(err, owner.ReleaseRegistration())
	}
	if locked {
		return true, nil
	}
	if err := owner.ReleaseRegistration(); err != nil {
		return false, err
	}
	state.Services.Logger.Warn("daemon.refused", orchlog.Text("reason", "backing store lock"))
	return false, nil
}

// validateDaemonLaunch rejects a malformed launch credential before trying to claim the daemon.
func validateDaemonLaunch(state *server.DaemonState) error {
	credential := launch.ReadLaunchCredential(os.Getenv)
	if credential.Kind != launch.LaunchMalformed {
		return nil
	}
	state.Services.Logger.Error("launch.invalid-key", orchlog.Text("value", credential.Value))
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
	Key      string                  `json:"key"`
	Type     string                  `json:"type"`
	NewState string                  `json:"newState"`
	Cost     proto.Optional[float64] `json:"cost"`
	Task     string                  `json:"task"`
}

// presenceEventOf reads the presence fields of one notify event, by the variant it holds.
func presenceEventOf(event proto.NotifyEvent) (presenceEvent, error) {
	kind, err := event.Kind()
	if err != nil {
		return presenceEvent{}, err
	}
	switch kind {
	case proto.NotifyEventKindTransition:
		return readTransitionPresence(event)
	case proto.NotifyEventKindAsking:
		return readAskingPresence(event)
	case proto.NotifyEventKindMessage:
		return readMessagePresence(event)
	case proto.NotifyEventKindClosed:
		return readClosedPresence(event)
	case proto.NotifyEventKindHarness:
		return readHarnessPresence(event)
	case proto.NotifyEventKindTask:
		return readTaskPresence(event)
	default:
		return presenceEvent{}, fmt.Errorf("notify event kind %q has no presence fields", kind)
	}
}

func readPresence[T any](event proto.NotifyEvent, decode func(proto.NotifyEvent) (T, error), fields func(T) presenceEvent) (presenceEvent, error) {
	variant, err := decode(event)
	if err != nil {
		return presenceEvent{}, err
	}
	return fields(variant), nil
}

// readTransitionPresence reads the presence fields of a transition event.
func readTransitionPresence(event proto.NotifyEvent) (presenceEvent, error) {
	return readPresence(event, proto.NotifyEvent.AsTransition, func(variant proto.NotifyEventTransition) presenceEvent {
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState), Cost: variant.Cost, Task: variant.Task}
	})
}

// readAskingPresence reads the presence fields of an asking event.
func readAskingPresence(event proto.NotifyEvent) (presenceEvent, error) {
	return readPresence(event, proto.NotifyEvent.AsAsking, func(variant proto.NotifyEventAsking) presenceEvent {
		return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState), Cost: variant.Cost, Task: variant.Task}
	})
}

// readMessagePresence reads the presence fields of a message event.
func readMessagePresence(event proto.NotifyEvent) (presenceEvent, error) {
	variant, err := event.AsMessage()
	if err != nil {
		return presenceEvent{}, err
	}
	return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState)}, nil
}

// readClosedPresence reads the presence fields of a closed event.
func readClosedPresence(event proto.NotifyEvent) (presenceEvent, error) {
	variant, err := event.AsClosed()
	if err != nil {
		return presenceEvent{}, err
	}
	return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState)}, nil
}

// readHarnessPresence reads the presence fields of a harness event.
func readHarnessPresence(event proto.NotifyEvent) (presenceEvent, error) {
	variant, err := event.AsHarness()
	if err != nil {
		return presenceEvent{}, err
	}
	return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState)}, nil
}

// readTaskPresence reads the presence fields of a task event.
func readTaskPresence(event proto.NotifyEvent) (presenceEvent, error) {
	variant, err := event.AsTask()
	if err != nil {
		return presenceEvent{}, err
	}
	return presenceEvent{Key: variant.Key, Type: string(variant.Type), NewState: string(variant.NewState), Task: variant.Task}, nil
}

// StartDaemon boots orchd and returns its state. A daemon that another holds, or that is refused its
// claim, comes back with nothing started. asMain is whether this process is the daemon itself: only
// then do crashes end the process. reg declares the settings orchd serves. exit ends the process when
// orchd stops or crashes.
func StartDaemon(ctx context.Context, reg *settings.Registry, asMain bool, exit func(int)) (*server.DaemonState, error) {
	clock := time.Now
	rt, err := openDaemonRuntime(ctx, reg, clock)
	if err != nil {
		return nil, err
	}
	state := buildDaemonState(ctx, reg, rt, clock)
	if asMain {
		watchDaemonCrashes(state, exit)
	}
	claimed, err := claimAndServe(ctx, state, rt.hostFacts)
	if err != nil {
		return nil, errors.Join(err, state.Store.Close())
	}
	if !claimed {
		return state, state.Store.Close()
	}
	if err := startDaemonLoops(ctx, state, rt.clientServices.Logger, asMain, exit); err != nil {
		return nil, err
	}
	return state, nil
}

// daemonRuntime is what a daemon builds before its state exists: the services, the store and the
// paths the state is composed from.
type daemonRuntime struct {
	clientServices types.Services
	hostFacts      setup.HostFacts
	directory      types.OrchDir
	root           string
	probe          processidentity.InstanceProbe
	db             *store.Handle
	boot           server.Boot
	workCtx        context.Context
	stopWork       context.CancelFunc
	daemonServices types.DaemonServices
}

// openDaemonRuntime opens the client services, the store and the model catalogue a daemon starts from.
func openDaemonRuntime(ctx context.Context, reg *settings.Registry, clock func() time.Time) (daemonRuntime, error) {
	proc := proto.Orchd
	clientServices, err := services.CreateServices(reg, services.ServicesOptions{Proc: proto.Some(proc), Now: clock})
	if err != nil {
		return daemonRuntime{}, err
	}
	hostFacts := setup.NewHostFacts()
	directory := clientServices.OrchDir
	root, err := daemonPackageRoot()
	if err != nil {
		return daemonRuntime{}, err
	}
	var probe processidentity.InstanceProbe = processidentity.OSProbe{}
	db, err := store.OpenHandle(ctx, string(directory), storeBusyTimeout)
	if err != nil {
		return daemonRuntime{}, err
	}
	entrypoint, err := client.DaemonEntrypoint(os.Getenv)
	if err != nil {
		return daemonRuntime{}, err
	}
	boot, err := server.BootState(entrypoint, clock())
	if err != nil {
		return daemonRuntime{}, err
	}
	// Everything orchd starts runs on the work context, so stopping the work ends it: a harness the
	// model catalogue asks is a child process, and it stops with orchd.
	workCtx, stopWork := context.WithCancel(context.Background())
	hostOS := string(hostFacts.Os)
	models := adapters.CreateModelCatalogue(workCtx, directory, adapters.CatalogueDependencies{
		Store:  db.Get(),
		Logger: clientServices.Logger,
		Runner: run.Exec,
		BinaryStamp: func(bin string) proto.Optional[string] {
			return proto.NonEmpty(util.BinaryStamp(os.Getenv, bin, hostOS))
		},
	})
	// Settings are the base layer: composed first, held as state, and every subsystem above is served
	// from them or told of their changes.
	daemonServices := services.DaemonServicesOf(reg, clientServices, models)
	return daemonRuntime{
		clientServices: clientServices, hostFacts: hostFacts, directory: directory, root: root, probe: probe,
		db: db, boot: boot, workCtx: workCtx, stopWork: stopWork, daemonServices: daemonServices,
	}, nil
}

// buildDaemonState composes orchd's state: the held PTYs, the backends, the fleet and the host links.
func buildDaemonState(ctx context.Context, reg *settings.Registry, rt daemonRuntime, clock func() time.Time) *server.DaemonState {
	daemonServices := rt.daemonServices
	db := rt.db
	directory := rt.directory
	probe := rt.probe
	// orchd holds a held or headless agent's process, so its exit is an event: liveness is read at once.
	var state *server.DaemonState
	processEnded := func() {
		if state != nil && state.LivenessTick != nil {
			state.LivenessTick.Pass()
		}
	}
	held := server.NewPtyHold(pty.NodePtyProvider{Logger: daemonServices.Logger}, pty.HeldScreens, func() types.HeldPtySettings {
		current, err := daemonServices.Settings.Current()
		if err != nil {
			warnOf(daemonServices.Logger, "settings.read-failed", err)
		}
		return current.Pty
	}, func(key string, ended types.PtyExit, screen string) {
		logHeldExit(daemonServices.Logger, key, ended, screen)
	}, processEnded, daemonServices.Logger)
	observeToolExec := func(exec types.ToolExecRecord) {
		fields := []types.LogField{orchlog.Text("binary", exec.Binary), orchlog.Text("args", strings.Join(exec.Args, " ")), orchlog.Int("attempt", int64(exec.Attempt)), orchlog.Bool("ok", exec.OK), orchlog.Int("elapsedMs", exec.ElapsedMs)}
		current, _ := state.Services.Settings.Current()
		if exec.ElapsedMs >= current.Logging.SlowToolMS {
			state.Services.Logger.Warn("tool.slow", fields...)
		} else {
			state.Services.Logger.Debug("tool.exec", fields...)
		}
	}
	// orchd is where the backends are composed: each one reads and records its agents through these records,
	// a held agent reaches its PTY through the held PTYs, and a headless exit wakes the liveness pass.
	liveness := processplace.NewLiveness(probe, db)
	book := presence.NewBook(db, directory, liveness, func(err error) {
		daemonServices.Logger.Error("history.append-failed", orchlog.Text("error", err.Error()))
	})
	backends := registry.NewRegistry(ctx, os.Getenv, clock, mathrand.Float64, book.Records(), held, processEnded, observeToolExec, daemonServices.Logger)

	wake := server.CreateWakeSignal()
	state = &server.DaemonState{
		Boot:        rt.boot,
		Services:    daemonServices,
		Registry:    reg,
		Clock:       clock,
		Directory:   directory,
		Store:       db,
		Probe:       probe,
		Liveness:    liveness,
		StatusCache: server.NewStatusCache(),
		Census:      entities.NewCensus(backends),
		Notifiers:   sinks.NewNotifiers(backends.Notifiers()...),
		Backends:    backends,
		Work:        rt.workCtx,
		StopWork:    rt.stopWork,
		Wake:        wake,
		Events:      server.NewEvents(),
		StatusLog:   server.NewStatusLog(),
		Control:     control.NewPrompts(),
		Held:        held,
		Pipes:       nodePipesProvider{logger: daemonServices.Logger},
		Root:        rt.root,
	}
	state.Receipts = server.NewReceipts(func() float64 {
		current, _ := daemonServices.Settings.Current()
		return float64(current.Links.ReceiptTTLMS)
	}, clock)
	capacity := server.NewCapacityCache(directory, db.Get(), book)
	state.Capacity = capacity
	state.Presence = book
	state.Fleet = server.NewFleet(&state.Links, db, book, liveness, state.Census, daemonServices.GlobalSettings, rt.root, daemonServices.Logger, clock)
	linkHosts(ctx, state, clock)
	hookStoreReports(ctx, state, clock)
	return state
}

// logHeldExit logs the exit of an agent whose held PTY ended.
func logHeldExit(logger types.Logger, key string, ended types.PtyExit, screen string) {
	signal := orchlog.Null("signal")
	if ended.Signal.Set {
		signal = orchlog.Int("signal", ended.Signal.Value)
	}
	agentLogger := logger.ForAgent(types.AgentId(key))
	if ended.ExitCode == 0 {
		agentLogger.Info("held.exit", orchlog.Int("exitCode", ended.ExitCode), signal, orchlog.Text("screen", screen))
	} else {
		agentLogger.Warn("held.exit", orchlog.Int("exitCode", ended.ExitCode), signal, orchlog.Text("screen", screen))
	}
}

// watchDaemonCrashes ends the process when an abort reaches this daemon.
func watchDaemonCrashes(state *server.DaemonState, exit func(int)) {
	crashes := make(chan os.Signal, 1)
	signal.Notify(crashes, syscall.SIGABRT)
	go func() {
		for range crashes {
			logFatalAndExit(state, "uncaught exception", errors.New("aborted"), exit)
		}
	}()
}

// linkHosts starts the host links, and the handlers that take what a linked host reports.
func linkHosts(ctx context.Context, state *server.DaemonState, clock func() time.Time) {
	hostEvents := func(host types.LinkedHost, event types.NotifyEvent) {
		if err := server.ApplyHostEvent(ctx, state, host, event, clock()); err != nil {
			warnOf(state.Services.Logger, "host.event-failed", err)
		}
	}
	hostAgents := func(host types.LinkedHost, rows []proto.StatusRow, askedAt int64) {
		if err := server.ReconcileHostAgents(ctx, state, host, rows, askedAt, clock()); err != nil {
			warnOf(state.Services.Logger, "host.agents-failed", err)
		}
	}
	hostChanged := func(string) {
		probed, err := state.Presence.ProbeAllProcesses(ctx)
		if err != nil {
			warnOf(state.Services.Logger, "presence.probe-failed", err)
			return
		}
		if probed {
			state.Capacity.ForgetCapacity(state.Directory)
		}
	}
	currentSettings := func() types.GlobalSettings {
		current, _ := state.Services.Settings.Current()
		return current
	}
	state.Hosts = link.NewHostLinks(ctx, state.Directory, state.Store.Get(), currentSettings, state.Services.Logger, clock, hostEvents, hostAgents, hostChanged)
}

// hookStoreReports tells the store where its write failures, runs and drains are reported.
func hookStoreReports(ctx context.Context, state *server.DaemonState, clock func() time.Time) {
	state.Store.Get().ReportWriteFailures(func(err error) {
		state.Services.Logger.Error("store.write-failed", orchlog.Text("error", err.Error()))
	})
	state.Store.Get().OnRunUpserted(func(upserted *store.Store, record proto.RunRecord) {
		if err := servercouncil.ScoreFinishedRun(ctx, upserted, state.Presence, record, clock()); err != nil {
			warnOf(state.Services.Logger, "council.score-failed", err)
		}
	})
	state.Store.Get().ReportDrains(func(drain store.DrainRecord) {
		state.Services.Logger.Trace("store.drained", orchlog.Int("rows", int64(drain.Rows)), orchlog.Bool("batched", drain.Batched), orchlog.Number("elapsedMs", drain.ElapsedMs))
	})
}

// claimAndServe validates the launch, claims the daemon, and starts its RPC server and its host links.
// It reports whether this process claimed the daemon.
func claimAndServe(ctx context.Context, state *server.DaemonState, hostFacts setup.HostFacts) (bool, error) {
	if err := validateDaemonLaunch(state); err != nil {
		return false, err
	}
	claimed, err := claimDaemonOwnership(ctx, state)
	if err != nil {
		return false, err
	}
	if !claimed {
		return false, nil
	}
	current, err := state.Services.Settings.Current()
	if err != nil {
		return false, errors.Join(err, releaseOwnership(state.Directory, state.Probe))
	}
	state.Services.Logger.SetLevel(levelFor(current.Logging.Level))
	handlerTable, err := table.RpcHandlers(state, hostFacts)
	if err != nil {
		return false, errors.Join(err, releaseOwnership(state.Directory, state.Probe))
	}
	tcpPort := current.Daemon.TCPPort
	rpcServer, err := server.StartRpcServer(ctx, state, handlerTable, types.RpcServerOptions{
		HoldsDaemonLock: true,
		Logger:          state.Services.Logger,
		SubscriberQueueBytes: func() int64 {
			now, _ := state.Services.Settings.Current()
			return now.Daemon.SubscriberQueueBytes
		},
		Monitor: func() types.OrchSettingsMonitor {
			now, _ := state.Services.Settings.Current()
			return now.Monitor
		},
		TcpPort: proto.Some(tcpPort),
		OnTcpError: func(err error, port int64) {
			state.Services.Logger.Error("daemon.tcp-listener-failed", orchlog.Int("port", port), orchlog.Text("error", err.Error()))
		},
		OnBridgeAttached: func(key string) {
			go func() {
				if err := handlers.Outbox(state).Redeliver(ctx, key); err != nil {
					state.Services.Logger.Error("outbox.redeliver-failed", orchlog.Text("target", key), orchlog.Text("error", err.Error()))
				}
			}()
			state.Wake.Wake()
		},
	})
	if err != nil {
		return false, errors.Join(err, releaseOwnership(state.Directory, state.Probe))
	}
	state.Mu.Lock()
	state.Server = rpcServer
	state.Mu.Unlock()

	// A link dies with the orchd that held it: the last instant each was seen is when it ended.
	if err := state.Store.Get().CloseOrphanedHostLinks(ctx); err != nil {
		return false, err
	}
	// A caller on a linked host proves its process over that host's link.
	// Follow every host that runs an agent this one asked for, from the moment orchd starts.
	if err := state.Hosts.Follow(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// startDaemonLoops starts what a claimed daemon runs: the settings followers, the liveness tick, the
// work loop and the outbox. Then it watches for the stop signals and logs that the daemon started.
func startDaemonLoops(ctx context.Context, state *server.DaemonState, logger types.Logger, asMain bool, exit func(int)) error {
	// orchd gates every spawn on the catalogues; reading them at boot keeps that gate off the
	// harness binaries, and re-stamps whatever went stale while no daemon was running.
	adapters.WarmAdapterCatalogues(state.Work, state.Services.Models, state.Root, state.Presence, logger)

	// Each subsystem that holds something a setting shaped is told of the change and applies it at
	// once. The rest read the handler's held state when they act.
	subscribeSettingsChanges(state)
	if err := followModelChoices(state); err != nil {
		return err
	}
	if err := state.Services.SettingsHandler.FollowGlobal(); err != nil {
		return err
	}

	paintByString := server.CreatePanePainter(ctx, state.Backends, state.Store.Get(), state.Presence)
	paintPane := func(agent types.AgentId, snapshot types.PaneStatusSnapshot) error {
		return paintByString(agent, snapshot)
	}
	publishPresenceEvent := makePresencePublisher(ctx, state, paintPane)
	// A settings file that does not read stops the start here, before any loop reads it.
	if _, err := state.Services.Settings.Current(); err != nil {
		state.Services.SettingsHandler.Stop()
		return err
	}
	tick := server.StartLivenessTick(state, ctx, state.Directory, state.Store, state.Capacity, state.Control, func() int64 {
		current, _ := state.Services.Settings.Current()
		return current.Daemon.LivenessPollMS
	}, publishPresenceEvent, state.Services.Logger, func() int64 {
		now, _ := state.Services.Settings.Current()
		return now.Retention.EndedAgentRowsMS
	})
	state.Mu.Lock()
	state.LivenessTick = tick
	state.WorkLoopRunning = true
	state.Mu.Unlock()
	startWorkLoop(ctx, state, asMain, exit)

	// The outbox drains when something changes: a write enters it, or an agent's status or link does.
	go runOutboxLoop(state.Work, state)
	watchDaemonStops(ctx, state, exit)
	logDaemonStarted(state)
	return nil
}

// subscribeSettingsChanges tells each subsystem that holds a setting shaped by a change of it.
func subscribeSettingsChanges(state *server.DaemonState) {
	settingsHandler := state.Services.SettingsHandler
	settingsHandler.Subscribe(func(change types.SettingsChange) {
		var fields []types.LogField
		if change.Kind == types.SettingsChangeProject {
			fields = append(fields, orchlog.Text("project", change.Directory))
		}
		state.Services.Logger.Info("config.reloaded", fields...)
	})
	settingsHandler.Subscribe(func(types.SettingsChange) { state.Capacity.ForgetCapacity(state.Directory) })
	settingsHandler.Subscribe(func(change types.SettingsChange) {
		if change.Kind != types.SettingsChangeGlobal {
			return
		}
		current, err := state.Services.Settings.Current()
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
		current, err := state.Services.Settings.Current()
		if err != nil {
			warnOf(state.Services.Logger, "config.warning", err)
			return
		}
		state.Services.Logger.SetLevel(levelFor(current.Logging.Level))
	})
}

// followModelChoices re-asks the harnesses for their models when a global setting changes the choices,
// and reads the choices at start. A model settings change reaches the next spawn, never a running agent:
// re-asking the harnesses is what lets a newly named model be offered and admitted.
func followModelChoices(state *server.DaemonState) error {
	daemonServices := state.Services
	installed, err := daemonServices.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	modelChoices, err := modelChoicesOf(nil)
	if err != nil {
		return err
	}
	if installed != nil {
		global, err := daemonServices.GlobalSettings()
		if err != nil {
			return err
		}
		modelChoices, err = modelChoicesOf(&global)
		if err != nil {
			return err
		}
	}
	daemonServices.SettingsHandler.Subscribe(func(change types.SettingsChange) {
		if change.Kind != types.SettingsChangeGlobal {
			return
		}
		global, err := daemonServices.GlobalSettings()
		if err != nil {
			warnOf(state.Services.Logger, "config.warning", err)
			return
		}
		nextChoices, err := modelChoicesOf(&global)
		if err != nil {
			warnOf(state.Services.Logger, "config.warning", err)
			return
		}
		if nextChoices == modelChoices {
			return
		}
		modelChoices = nextChoices
		go refreshModelCatalogues(state)
	})
	return nil
}

// refreshModelCatalogues asks the harnesses again for the models they offer.
func refreshModelCatalogues(state *server.DaemonState) {
	if err := adapters.RefreshAdapterCatalogues(state.Work, state.Services.Models, state.Root, state.Presence); err != nil {
		state.Services.Logger.Warn("models.refresh-failed", orchlog.Text("error", err.Error()))
	}
}

// makePresencePublisher returns the function that paints an agent's pane for each presence event,
// releases the session of an exited agent, and publishes the event.
func makePresencePublisher(ctx context.Context, state *server.DaemonState, paintPane func(agent types.AgentId, snapshot types.PaneStatusSnapshot) error) func(proto.NotifyEvent) {
	return func(event proto.NotifyEvent) {
		fields, err := presenceEventOf(event)
		if err != nil {
			warnOf(state.Services.Logger, "event.unreadable", err)
			return
		}
		published := event
		paintAgentPresence(state, paintPane, fields)
		// An agent whose process is gone lets go of the session orchd held for it, and of the server
		// that session borrowed.
		if fields.Type == "transition" && fields.NewState == "exited" {
			key := fields.Key
			go func() {
				if err := state.Sessions.End(ctx, key); err != nil {
					state.Services.Logger.ForAgent(types.AgentId(key)).Warn("held-session.end-failed", orchlog.Text("message", err.Error()))
				}
			}()
		}
		server.PublishFromOrchd(state, published)
		state.Wake.Wake()
	}
}

// paintAgentPresence paints the pane of an agent presence event. The agent no longer paints its own
// pane: its bundle carries no plexer.
func paintAgentPresence(state *server.DaemonState, paintPane func(agent types.AgentId, snapshot types.PaneStatusSnapshot) error, fields presenceEvent) {
	if !shared.IsAgentId(fields.Key) {
		return
	}
	var paint *types.PaneStatusSnapshot
	switch fields.Type {
	case "transition", "asking":
		cost := 0.0
		if fields.Cost.Set {
			cost = fields.Cost.Value
		}
		paint = &types.PaneStatusSnapshot{State: fields.NewState, Task: fields.Task, Cost: cost}
	case "closed":
		paint = &types.PaneStatusSnapshot{State: "closed", Cost: 0}
	}
	if paint != nil {
		if err := paintPane(types.AgentId(fields.Key), *paint); err != nil {
			warnOf(state.Services.Logger, "pane.paint-failed", err)
		}
	}
}

// startWorkLoop runs the work loop on the work context. A failure ends a main daemon, and is logged otherwise.
func startWorkLoop(ctx context.Context, state *server.DaemonState, asMain bool, exit func(int)) {
	continuous := true
	finished := make(chan struct{})
	state.WorkLoop = finished
	go func() {
		defer close(finished)
		err := server.RunWorkLoop(state.Work, state, types.WorkOptions{
			OrchDir: state.Directory,
			TickMs: func() int64 {
				current, _ := state.Services.Settings.Current()
				return current.Daemon.WorkTickMS
			},
			Signal:      state.Work,
			Continuous:  proto.Some(continuous),
			Settings:    state.Services.Settings,
			SettingsFor: state.Services.SettingsFor,
			Deliver: func(key, text, id string) (types.DeliveryAck, error) {
				return handlers.DeliverTaskPrompt(ctx, state, key, text, id)
			},
			OnEvent: func(event types.NotifyEvent) { server.PublishFromOrchd(state, event) },
			Logger:  state.Services.Logger,
		}, func(waitCtx context.Context, timeoutMs int64) error {
			return state.Wake.Next(waitCtx, time.Duration(timeoutMs)*time.Millisecond)
		})
		state.Mu.Lock()
		state.WorkLoopRunning = false
		state.Mu.Unlock()
		if err != nil && state.Work.Err() == nil {
			if asMain {
				logFatalAndExit(state, "unhandled rejection", err, exit)
				return
			}
			state.Services.Logger.Error("work-loop.failed", orchlog.Text("error", err.Error()))
		}
	}()
}

// watchDaemonStops shuts the daemon down when it is told to stop.
func watchDaemonStops(ctx context.Context, state *server.DaemonState, exit func(int)) {
	stops := make(chan os.Signal, 1)
	signal.Notify(stops, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		received := <-stops
		name := "SIGTERM"
		if received == syscall.SIGINT {
			name = "SIGINT"
		}
		shutDown(ctx, state, name, exit)
	}()
}

// logDaemonStarted logs the start of the daemon with its transport and its TCP endpoint.
func logDaemonStarted(state *server.DaemonState) {
	transport := "unknown"
	tcp := orchlog.Null("tcp")
	if state.Server != nil {
		transport = state.Server.Transport()
		if endpoint := state.Server.TcpEndpoint(); endpoint != "" {
			tcp = orchlog.Text("tcp", endpoint)
		}
	}
	state.Services.Logger.Info("daemon.started", orchlog.Int("pid", int64(os.Getpid())), orchlog.Text("hash", state.Boot.CodeHash), orchlog.Text("transport", transport), tcp)
}
