package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// notifyTestOutcome is what one sink answered to a test event.
type notifyTestOutcome = struct {
	Ok   bool   `json:"ok"`
	Sink string `json:"sink"`
}

// lookupBinary finds an executable on this machine's PATH.
func lookupBinary(name string) *string {
	found := util.BinaryPath(os.Getenv, name, runtime.GOOS)
	if found == "" {
		return nil
	}
	return &found
}

// ringBell writes the terminal bell to a terminal device, as the sound notifier's last resort.
func ringBell(device string) {
	file, err := os.OpenFile(device, os.O_WRONLY, 0)
	if err != nil {
		return
	}
	_, _ = file.WriteString("\a")
	_ = file.Close()
}

// postWebhook posts a notification payload to a webhook, and reports whether it answered with success.
func postWebhook(ctx context.Context, url, contentType, payload string, timeout time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(payload))
	if err != nil {
		return false, err
	}
	request.Header.Set("Content-Type", contentType)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	return response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices, nil
}

// playSound plays the notification sound on this machine.
func playSound(ctx context.Context) bool {
	return notify.PlayDing(ctx, os.Getenv, notify.ExistingSoundFile, notify.ExecSoundRunner, ringBell)
}

// soundPlayable reports whether this machine has a sound player.
func soundPlayable() bool { return notify.SoundAvailable(os.Getenv) }

// builtinNotifiers are the notifiers orchd delivers through on this machine.
func builtinNotifiers() []types.Notifier {
	return notify.CreateBuiltinNotifiers(os.Getenv, notify.ExistingSoundFile, run.Exec, soundPlayable, playSound, postWebhook)
}

// sinkFields is one configured sink as the notify label reads it.
func sinkFields(sink types.NotifyEntry) (map[string]any, error) {
	raw, err := json.Marshal(sink)
	if err != nil {
		return nil, err
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// checkFindings is what doctor's results read as over the socket: each fix described, never carried.
func checkFindings(results []types.CheckResult) ([]orchd.CheckFinding, error) {
	raw, err := json.Marshal(results)
	if err != nil {
		return nil, err
	}
	findings := []orchd.CheckFinding{}
	if err := json.Unmarshal(raw, &findings); err != nil {
		return nil, err
	}
	return findings, nil
}

// doctorContextOf is what orchd runs doctor with on this machine, for the project the asking CLI sits in.
func doctorContextOf(state *server.DaemonState, project string) (doctor.DoctorContext, error) {
	services := state.Services
	state.Mu.Lock()
	rpc := state.Server
	state.Mu.Unlock()
	var socket *string
	if rpc != nil {
		transport := rpc.Transport()
		socket = &transport
	}
	packageRoot := state.PackageRoot()
	installed, err := util.PackageManifestAt(packageRoot)
	if err != nil {
		return doctor.DoctorContext{}, err
	}
	current, err := services.Settings.CurrentOrNull()
	if err != nil {
		return doctor.DoctorContext{}, err
	}
	var running orchd.OrchRuntime
	if current != nil {
		running = current.Runtime
	}
	return doctor.DoctorContext{
		OrchDir:      services.OrchDir,
		Logger:       services.Logger,
		Models:       services.Models,
		Project:      project,
		Socket:       socket,
		Pipes:        state.Pipes,
		Binding:      doctor.PipesBindingProbe(state.Pipes),
		Client:       http.DefaultClient,
		Store:        state.Store.Get(),
		Getenv:       os.Getenv,
		HostOS:       runtime.GOOS,
		TempDir:      os.TempDir(),
		Home:         shared.HomeDir(os.Getenv),
		Alive:        func(pid int64) bool { return processidentity.ProcessIsAlive(int(pid)) },
		Lookup:       lookupBinary,
		Runner:       run.Exec,
		PackageRoot:  packageRoot,
		CommandNames: state.CommandNames(),
		Installed:    installed,
		Running:      running,
		Now:          time.Now,
	}, nil
}

// DoctorRun runs doctor's checks, by orchd, on itself and this machine; with `fix`, its fixes too.
func DoctorRun(ctx context.Context, state *server.DaemonState, params wire.DoctorParams) (wire.DoctorResult, error) {
	doctorContext, err := doctorContextOf(state, params.Project)
	if err != nil {
		return wire.DoctorResult{}, err
	}
	rerun := func() ([]types.CheckResult, error) {
		return doctor.RunDoctor(ctx, doctorContext)
	}
	initial, err := rerun()
	if err != nil {
		return wire.DoctorResult{}, err
	}
	if !params.Fix {
		findings, err := checkFindings(initial)
		if err != nil {
			return wire.DoctorResult{}, err
		}
		return wire.DoctorResult{Results: findings, Changes: []string{}}, nil
	}
	if params.Only == nil {
		settled, err := doctor.ApplyFixesUntilSettled(initial, rerun)
		if err != nil {
			return wire.DoctorResult{}, err
		}
		findings, err := checkFindings(settled.Results)
		if err != nil {
			return wire.DoctorResult{}, err
		}
		return wire.DoctorResult{Results: findings, Changes: settled.Applied}, nil
	}
	named := map[string]bool{}
	for _, id := range params.Only {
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
	findings, err := checkFindings(results)
	if err != nil {
		return wire.DoctorResult{}, err
	}
	return wire.DoctorResult{Results: findings, Changes: fixed.Applied}, nil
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
	var event orchd.NotifyEvent
	err = event.FromNotifyEvent0(orchd.NotifyEvent0{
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
	failures := make([]error, len(settings.Notify))
	var group sync.WaitGroup
	for index, sink := range settings.Notify {
		group.Add(1)
		go func() {
			defer group.Done()
			fields, err := sinkFields(sink)
			if err != nil {
				failures[index] = err
				return
			}
			delivered, err := notify.Deliver(ctx, services.OrchDir, settings, sink, types.NotifyEvent(event), services.Logger, os.Getenv, notify.ExistingSoundFile, run.Exec, soundPlayable, playSound, postWebhook)
			results[index] = notifyTestOutcome{Sink: notify.NotifySinkLabel(fields), Ok: err == nil && delivered}
		}()
	}
	group.Wait()
	for _, failure := range failures {
		if failure != nil {
			return wire.NotifyTestResult{}, failure
		}
	}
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

// currentInstall is the install settings a probe reads out of a settings file, or nil when the file
// does not load.
func currentInstall(current *types.OrchSettings) *types.InstallSettings {
	if current == nil {
		return nil
	}
	return &types.InstallSettings{
		Runtime: current.Runtime, Enabled: current.Enabled,
		Fleet: types.InstallSettingsFleet{
			MaxAgentsTotal: current.Fleet.MaxAgentsTotal, MaxAgentsPerSpace: current.Fleet.MaxAgentsPerSpace,
			MinFreeMemoryMB: current.Fleet.MinFreeMemoryMB, CrossSpace: current.Fleet.CrossSpace,
		},
		Mail: current.Mail, Queue: current.Queue, Retention: current.Retention, Logging: current.Logging,
		Timeouts: current.Timeouts, Servers: current.Servers, Notify: current.Notify, Notification: current.Notification,
		Agents: current.Agents, DeniedCommands: current.DeniedCommands, SettingsFile: current.SettingsFile,
		Project: current.Project, Hosts: current.Hosts, Links: current.Links, Spaces: current.Spaces,
		Daemon: current.Daemon, Pty: current.Pty, Attach: current.Attach, Doctor: current.Doctor,
		Grants: current.Grants, Update: current.Update, Tiling: current.Tiling, Counts: current.Counts,
		Monitor: current.Monitor, MonitorTool: current.MonitorTool, GatedCommands: current.GatedCommands,
		Questions: current.Questions, Skills: current.Skills,
	}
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
				if err := RefuseChained(request, *params.Host); err != nil {
					return wire.NotifierProbeResult{}, err
				}
				hostLink, err := state.Hosts.Link(*params.Host)
				if err != nil {
					return wire.NotifierProbeResult{}, err
				}
				return link.Call[wire.NotifierProbeResult](ctx, hostLink, "notifier-probe", wire.NotifierProbeParams{Host: nil}, 0)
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
