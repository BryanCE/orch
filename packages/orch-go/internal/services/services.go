// Package services composes the process-wide services at an application root.
package services

import (
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ServicesOptions are optional overrides for process services.
type ServicesOptions struct {
	OrchDir  orchd.Optional[types.OrchDir]
	Settings types.SettingsManager
	Logger   types.Logger
	Proc     orchd.Optional[types.LogProc]
	host     *types.Host
}

// CreateServices builds a process's services once, at a root. Nothing below a root calls this. A client (the CLI, the web UI) runs on these; orchd adds what only it holds, its model catalogue, at its own root.
func CreateServices(reg *settings.Registry, facts machine.Facts, options ...ServicesOptions) (types.Services, error) {
	var opts ServicesOptions
	if len(options) != 0 {
		opts = options[0]
	}
	orchDir := types.OrchDir("")
	if opts.OrchDir.Set {
		orchDir = opts.OrchDir.Value
	} else {
		fromEnv, err := orchdir.EnvOrchDir(facts.Getenv)
		if err != nil {
			return types.Services{}, err
		}
		orchDir = fromEnv
	}
	now := facts.Now
	manager := opts.Settings
	if manager == nil {
		manager = settings.FileSettingsManager(reg, orchDir)
	}
	logger := opts.Logger
	if logger == nil {
		proc := orchd.Cli
		if opts.Proc.Set {
			proc = opts.Proc.Value
		}
		logLevel := settings.LogLevelFor(facts.Getenv, settings.LogSettings{Logging: settings.LogLevelSettings{Level: types.LogLevel(manager.Effective().Logging.Level)}})
		logger = log.CreateLogger(types.LoggerOptions{File: log.LogFile(orchDir), Level: logLevel, Proc: proc, Now: now})
	}
	resolvedHost := opts.host
	if resolvedHost == nil {
		osValue := host.HostOsCurrent()
		release, _ := os.ReadFile("/proc/version")
		detected := host.DetectHost(osValue, string(release), facts.Getenv("WSL_DISTRO_NAME"))
		value := types.Host{Os: detected.Os, Wsl: detected.Wsl}
		resolvedHost = &value
	}
	return types.Services{Start: facts.Start, OrchDir: orchDir, Settings: manager, Logger: logger, Host: *resolvedHost, Now: now, Getenv: facts.Getenv, Environ: facts.Environ}, nil
}

// DaemonServicesOf is orchd's services over a client's: the settings handler composed first, as the
// base layer every setting is served from, and the model catalogue orchd's root builds. Nothing below a
// root calls this.
func DaemonServicesOf(reg *settings.Registry, client types.Services, models types.ModelCatalogue) types.DaemonServices {
	handler := settings.CreateSettingsHandler(reg, client.Settings, func(message string) {
		client.Logger.Warn("config.warning", log.Text("message", message))
	})
	return types.DaemonServices{
		OrchDir:         client.OrchDir,
		Logger:          client.Logger,
		Host:            client.Host,
		Settings:        settings.GlobalSettingsView(client.Settings),
		SettingsHandler: handler,
		SettingsFor:     handler.ForProject,
		Models:          models,
		Now:             client.Now,
	}
}
