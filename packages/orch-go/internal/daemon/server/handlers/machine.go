package handlers

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"os"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// notifyTestOutcome is what one sink answered to a test event.
type notifyTestOutcome = struct {
	Ok   bool   `json:"ok"`
	Sink string `json:"sink"`
}

// playSound plays the notification sound on this machine.
func playSound(ctx context.Context) bool {
	return sinks.PlayDing(ctx, os.Getenv, sinks.ExistingSoundFile, sinks.ExecSoundRunner, server.RingBell)
}

// soundPlayable reports whether this machine has a sound player.
func soundPlayable() bool { return sinks.SoundAvailable(os.Getenv) }

// builtinNotifiers are the notifiers orchd delivers through on this machine.
func builtinNotifiers() []types.Notifier {
	return sinks.CreateBuiltinNotifiers(os.Getenv, sinks.ExistingSoundFile, run.Exec, soundPlayable, playSound, notify.PostWebhook)
}

// checkFindings is what doctor's results read as over the socket: each fix described, never carried.
func checkFindings(results []types.CheckResult) []orchd.CheckFinding {
	if results == nil {
		return nil
	}
	findings := make([]orchd.CheckFinding, len(results))
	for index, result := range results {
		findings[index] = orchd.CheckFinding{
			Backends:       checkBackendsOf(result.Backends),
			Detail:         result.Detail,
			Fix:            checkFixOf(result.Fix),
			Id:             result.ID,
			IgnoredRecords: checkIgnoredOf(result.IgnoredRecords),
			Label:          result.Label,
			Status:         result.Status,
		}
	}
	return findings
}

// checkBackendsOf is the backend reports one check looked at, nil when the check carries none.
func checkBackendsOf(reports []types.DoctorBackendReport) *[]struct {
	Active        *bool     `json:"active,omitempty"`
	Detected      *bool     `json:"detected,omitempty"`
	Enabled       *bool     `json:"enabled,omitempty"`
	Id            string    `json:"id"`
	InsideSession bool      `json:"insideSession"`
	Roles         *[]string `json:"roles,omitempty"`
	Space         *string   `json:"space"`
} {
	if reports == nil {
		return nil
	}
	backends := make([]struct {
		Active        *bool     `json:"active,omitempty"`
		Detected      *bool     `json:"detected,omitempty"`
		Enabled       *bool     `json:"enabled,omitempty"`
		Id            string    `json:"id"`
		InsideSession bool      `json:"insideSession"`
		Roles         *[]string `json:"roles,omitempty"`
		Space         *string   `json:"space"`
	}, len(reports))
	for index, report := range reports {
		backends[index].Active = report.Active
		backends[index].Detected = report.Detected
		backends[index].Enabled = report.Enabled
		backends[index].Id = report.ID
		backends[index].InsideSession = report.InsideSession
		if report.Roles != nil {
			backends[index].Roles = &report.Roles
		}
		backends[index].Space = report.Space
	}
	return &backends
}

// checkFixOf is the fix one check offers, nil when it offers none.
func checkFixOf(fix *types.FixDescriptor) *struct {
	Description string `json:"description"`
	Destructive *bool  `json:"destructive,omitempty"`
} {
	if fix == nil {
		return nil
	}
	return &struct {
		Description string `json:"description"`
		Destructive *bool  `json:"destructive,omitempty"`
	}{Description: fix.Description, Destructive: fix.Destructive}
}

// checkIgnoredOf is the malformed records one check skipped, nil when it skipped none.
func checkIgnoredOf(records []types.IgnoredPresenceRecord) *[]struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
} {
	if len(records) == 0 {
		return nil
	}
	ignored := make([]struct {
		Path   string `json:"path"`
		Reason string `json:"reason"`
	}, len(records))
	for index, record := range records {
		ignored[index].Path = record.Path
		ignored[index].Reason = record.Reason
	}
	return &ignored
}

// doctorContextOf is what orchd runs doctor with on this machine, for the project the asking CLI sits
// in: doctor's own context, with the installed orch's manifest and the runtime orch runs under.
func doctorContextOf(state *server.DaemonState, project string) (doctor.DoctorContext, error) {
	state.Mu.Lock()
	rpc := state.Server
	state.Mu.Unlock()
	var socket *string
	if rpc != nil {
		transport := rpc.Transport()
		socket = &transport
	}
	services := doctor.ContextOf(state, project, socket)
	installed, err := util.PackageManifestAt()
	if err != nil {
		return doctor.DoctorContext{}, err
	}
	current, err := state.Services.Settings.CurrentOrNull()
	if err != nil {
		return doctor.DoctorContext{}, err
	}
	services.Installed = installed
	if current != nil {
		services.Running = current.Runtime
	}
	return services, nil
}

// DoctorRun runs doctor's checks, by orchd, on itself and this machine; with `fix`, its fixes too.
func DoctorRun(ctx context.Context, state *server.DaemonState, params wire.DoctorParams) (wire.DoctorResult, error) {
	doctorContext, err := doctorContextOf(state, params.Project)
	if err != nil {
		return wire.DoctorResult{}, err
	}
	run := func() ([]types.CheckResult, error) {
		return doctor.RunDoctor(ctx, doctorContext)
	}
	// A fix may have written a settings file: load every one before checking again, as an edit would.
	rerun := func() ([]types.CheckResult, error) {
		if err := state.Services.SettingsHandler.Reload(); err != nil {
			return nil, err
		}
		return run()
	}
	initial, err := run()
	if err != nil {
		return wire.DoctorResult{}, err
	}
	if !params.Fix {
		return wire.DoctorResult{Results: checkFindings(initial), Changes: []string{}}, nil
	}
	if params.Only == nil {
		settled, err := doctor.ApplyFixesUntilSettled(initial, rerun)
		if err != nil {
			return wire.DoctorResult{}, err
		}
		return wire.DoctorResult{Results: checkFindings(settled.Results), Changes: settled.Applied}, nil
	}
	named := map[string]bool{}
	for _, id := range js.Elements(params.Only) {
		named[id] = true
	}
	selected := []types.CheckResult{}
	for _, result := range initial {
		if named[result.ID] {
			selected = append(selected, result)
		}
	}
	fixed, err := doctor.ApplyFixes(selected)
	if err != nil {
		return wire.DoctorResult{}, err
	}
	results, err := rerun()
	if err != nil {
		return wire.DoctorResult{}, err
	}
	return wire.DoctorResult{Results: checkFindings(results), Changes: fixed.Applied}, nil
}

// NotifyTest sends one test event in `state` to every configured sink; each answers whether it delivered.
func NotifyTest(ctx context.Context, state *server.DaemonState, params wire.NotifyTestParams) (wire.NotifyTestResult, error) {
	services := state.Services
	settings, err := services.Settings.Current()
	if err != nil {
		return wire.NotifyTestResult{}, err
	}
	identity, err := hosts.HostIdentity()
	if err != nil {
		return wire.NotifyTestResult{}, err
	}
	task := "orch notify test"
	tab := "notify"
	model := "test:medium"
	event, err := orchd.NewNotifyEventTransition(orchd.NotifyEventTransition{
		Type: orchd.NotifyEvent0Type("transition"),
		Key:  "test:notify",
		// A test event about no agent, sent from this machine.
		Host:     identity,
		Agent:    ptrOf("notify-test"),
		Tab:      &tab,
		Model:    &model,
		OldState: orchd.AgentStateWorking,
		NewState: params.State,
		Task:     &task,
		Ts:       time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	})
	if err != nil {
		return wire.NotifyTestResult{}, err
	}
	results := make([]notifyTestOutcome, len(settings.Notify))
	var group sync.WaitGroup
	for index, sink := range settings.Notify {
		group.Add(1)
		go func() {
			defer group.Done()
			delivered, err := sinks.Deliver(ctx, services.OrchDir, settings, sink, types.NotifyEvent(event), services.Logger, os.Getenv, sinks.ExistingSoundFile, run.Exec, soundPlayable, playSound, notify.PostWebhook)
			results[index] = notifyTestOutcome{Sink: notify.NotifySinkLabel(sink), Ok: err == nil && delivered}
		}()
	}
	group.Wait()
	return wire.NotifyTestResult{Results: results}, nil
}

// MachineHandlerSet is one handler for each method doctor, setup and `orch notify test` ask orchd
// to answer on this machine.
type MachineHandlerSet struct {
	Doctor             func(ctx context.Context, params wire.DoctorParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.DoctorResult, error)
	SetupPrerequisites func(ctx context.Context, params wire.SetupPrerequisitesParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.SetupPrerequisitesResult, error)
	SetupInstall       func(ctx context.Context, params wire.SetupInstallParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.SetupInstallResult, error)
	SetupIntegrate     func(ctx context.Context, params wire.SetupIntegrateParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.SetupIntegrateResult, error)
	NotifierProbe      func(ctx context.Context, params wire.NotifierProbeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.NotifierProbeResult, error)
	PlexersAvailable   func(ctx context.Context, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PlexersAvailableResult, error)
	NotifyTestMethod   func(ctx context.Context, params wire.NotifyTestParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.NotifyTestResult, error)
}

// backendInstaller is a backend as it declares what it needs installed.
type backendInstaller interface {
	Install() types.Prerequisite
}

// MachineHandlers builds the machine methods over `state`.
func MachineHandlers(state *server.DaemonState) MachineHandlerSet {
	return MachineHandlerSet{
		Doctor: func(ctx context.Context, params wire.DoctorParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.DoctorResult, error) {
			return DoctorRun(ctx, state, params)
		},
		SetupPrerequisites: func(ctx context.Context, params wire.SetupPrerequisitesParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SetupPrerequisitesResult, error) {
			return launch.SetupPrerequisites(ctx, os.Getenv, state.PackageRoot(), dbOf(state), params)
		},
		SetupInstall: func(ctx context.Context, params wire.SetupInstallParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SetupInstallResult, error) {
			return launch.SetupInstall(ctx, os.Getenv, state.PackageRoot(), dbOf(state), state.Services.Logger, params, run.Exec)
		},
		SetupIntegrate: func(ctx context.Context, params wire.SetupIntegrateParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SetupIntegrateResult, error) {
			return launch.SetupIntegrate(ctx, os.Getenv, state.Services, dbOf(state), params, state.PackageRoot())
		},
		NotifierProbe: func(ctx context.Context, params wire.NotifierProbeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.NotifierProbeResult, error) {
			if params.Host != nil {
				answer, err := ForwardTo[wire.NotifierProbeResult](ctx, state, request, *params.Host, "notifier-probe", wire.NotifierProbeParams{Host: nil})
				if err != nil {
					return wire.NotifierProbeResult{}, err
				}
				return answer, nil
			}
			current, err := state.Services.Settings.CurrentOrNull()
			if err != nil {
				return wire.NotifierProbeResult{}, err
			}
			choices, err := server.ProbeNotifiers(ctx, current, builtinNotifiers())
			if err != nil {
				return wire.NotifierProbeResult{}, err
			}
			return wire.NotifierProbeResult{Choices: choices}, nil
		},
		PlexersAvailable: func(ctx context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.PlexersAvailableResult, error) {
			plexers := []orchd.BackendId{}
			recommended := []orchd.BackendId{}
			for _, backend := range registry.AllBackends() {
				available, err := backend.IsAvailable(ctx)
				if err != nil {
					return wire.PlexersAvailableResult{}, err
				}
				if available {
					plexers = append(plexers, orchd.BackendId(backend.ID()))
				}
			}
			for _, backend := range registry.AllBackends() {
				installer, declares := backend.Unwrap().(backendInstaller)
				if !declares {
					continue
				}
				if wanted := installer.Install().Recommended; wanted != nil && *wanted {
					recommended = append(recommended, orchd.BackendId(backend.ID()))
				}
			}
			return wire.PlexersAvailableResult{Plexers: plexers, Recommended: recommended}, nil
		},
		NotifyTestMethod: func(ctx context.Context, params wire.NotifyTestParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.NotifyTestResult, error) {
			return NotifyTest(ctx, state, params)
		},
	}
}
