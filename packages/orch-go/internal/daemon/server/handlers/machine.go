package handlers

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DoctorRun runs doctor's checks, by orchd, on itself and this machine; with `fix`, its fixes too.
func DoctorRun(ctx context.Context, state *server.DaemonState, params wire.DoctorParams) (wire.DoctorResult, error) {
	services := state.Services
	var socket *string
	if state.Server != nil {
		transport := state.Server.Transport()
		socket = &transport
	}
	run := func() ([]types.CheckResult, error) {
		return doctor.RunDoctor(ctx, doctor.RunOptions{
			Project: params.Project,
			OrchDir: services.OrchDir,
			Logger:  services.Logger,
			Models:  services.Models,
			Socket:  socket,
			Pipes:   state.Pipes,
			Fetcher: http.DefaultClient,
		})
	}
	initial, err := run()
	if err != nil {
		return wire.DoctorResult{}, err
	}
	if !params.Fix {
		return wire.DoctorResult{Results: initial, Changes: []string{}}, nil
	}
	if params.Only == nil {
		results, applied, err := doctor.ApplyFixesUntilSettled(ctx, initial, run)
		if err != nil {
			return wire.DoctorResult{}, err
		}
		return wire.DoctorResult{Results: results, Changes: applied}, nil
	}
	named := map[string]bool{}
	for _, id := range *params.Only {
		named[id] = true
	}
	selected := []types.CheckResult{}
	for _, result := range initial {
		if named[result.Id] {
			selected = append(selected, result)
		}
	}
	applied, err := doctor.ApplyFixes(ctx, selected)
	if err != nil {
		return wire.DoctorResult{}, err
	}
	results, err := run()
	if err != nil {
		return wire.DoctorResult{}, err
	}
	return wire.DoctorResult{Results: results, Changes: applied}, nil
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
	event := orchd.NotifyEvent{
		Type: "transition",
		Key:  "test:notify",
		// A test event about no agent, sent from this machine.
		Host:     identity,
		Agent:    "notify-test",
		Tab:      &tab,
		Model:    &model,
		OldState: orchd.AgentStateWorking,
		NewState: params.State,
		Task:     &task,
		Ts:       time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	}
	results := make([]orchd.NotifyTestOutcome, len(settings.Notify))
	var group sync.WaitGroup
	for index, sink := range settings.Notify {
		group.Add(1)
		go func() {
			defer group.Done()
			results[index] = orchd.NotifyTestOutcome{Sink: notify.NotifySinkLabel(sink), Ok: notify.Deliver(ctx, services.OrchDir, settings, sink, event, services.Logger)}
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

// MachineHandlers builds the machine methods over `state`.
func MachineHandlers(state *server.DaemonState) MachineHandlerSet {
	return MachineHandlerSet{
		Doctor: func(ctx context.Context, params wire.DoctorParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.DoctorResult, error) {
			return DoctorRun(ctx, state, params)
		},
		SetupPrerequisites: func(ctx context.Context, params wire.SetupPrerequisitesParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SetupPrerequisitesResult, error) {
			return launch.SetupPrerequisites(ctx, params)
		},
		SetupInstall: func(ctx context.Context, params wire.SetupInstallParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SetupInstallResult, error) {
			return launch.SetupInstall(ctx, state.Services.Logger, params)
		},
		SetupIntegrate: func(ctx context.Context, params wire.SetupIntegrateParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.SetupIntegrateResult, error) {
			return launch.SetupIntegrate(ctx, state.Services, params)
		},
		NotifierProbe: func(ctx context.Context, params wire.NotifierProbeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.NotifierProbeResult, error) {
			if params.Host != nil {
				if err := RefuseChained(request, *params.Host); err != nil {
					return wire.NotifierProbeResult{}, err
				}
				link, err := state.Hosts.Link(*params.Host)
				if err != nil {
					return wire.NotifierProbeResult{}, err
				}
				return wire.CallNotifierProbe(ctx, link, wire.NotifierProbeParams{})
			}
			current, err := state.Services.Settings.CurrentOrNull()
			if err != nil {
				return wire.NotifierProbeResult{}, err
			}
			choices, err := server.ProbeNotifiers(ctx, currentInstall(current), state.Services.Settings.Notifiers())
			if err != nil {
				return wire.NotifierProbeResult{}, err
			}
			return wire.NotifierProbeResult{Choices: choices}, nil
		},
		PlexersAvailable: func(_ context.Context, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.PlexersAvailableResult, error) {
			plexers := []string{}
			recommended := []string{}
			for _, backend := range registry.AllBackends() {
				if backend.IsAvailable() {
					plexers = append(plexers, backend.ID())
				}
			}
			for _, backend := range registry.AllBackends() {
				if backend.Install().Recommended != nil && *backend.Install().Recommended {
					recommended = append(recommended, backend.ID())
				}
			}
			return wire.PlexersAvailableResult{Plexers: plexers, Recommended: recommended}, nil
		},
		NotifyTestMethod: func(ctx context.Context, params wire.NotifyTestParams, _ types.RpcEventEmitter, _ types.RpcRequestContext) (wire.NotifyTestResult, error) {
			return NotifyTest(ctx, state, params)
		},
	}
}

// currentInstall is the install settings a probe reads, or nil when the file does not load.
func currentInstall(current *types.OrchSettings) *types.InstallSettings {
	if current == nil {
		return nil
	}
	return &types.InstallSettings{OrchSettings: *current}
}
