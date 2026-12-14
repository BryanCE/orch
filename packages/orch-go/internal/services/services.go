// Package services composes the process-wide services at an application root.
package services

import (
	"os"
	"runtime"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ServicesOptions are optional overrides for process services.
type ServicesOptions struct {
	OrchDir  *types.OrchDir
	Settings types.SettingsManager
	Logger   types.Logger
	Proc     *types.LogProc
	Host     *types.Host
}

// The logger must exist even when settings are malformed, so the malformed file can be reported; a parse failure here reads as "no settings" for the log level only.
func settingsForLogLevel(manager types.SettingsManager) (value types.TunedSettings) {
	defer func() {
		if recover() != nil {
			value = settings.SettingsDefaults()
		}
	}()
	return manager.Effective()
}

// CreateServices builds a process's services once, at a root. Nothing below a root calls this. A client (the CLI, the web UI) runs on these; orchd adds what only it holds, its model catalogue, at its own root.
func CreateServices(options ...ServicesOptions) types.Services {
	var opts ServicesOptions
	if len(options) != 0 {
		opts = options[0]
	}
	orchDir := types.OrchDir("")
	if opts.OrchDir != nil {
		orchDir = *opts.OrchDir
	} else {
		orchDir = orchdir.EnvOrchDir(os.Getenv)
	}
	manager := opts.Settings
	if manager == nil {
		manager = settings.FileSettingsManager(orchDir)
	}
	logger := opts.Logger
	if logger == nil {
		proc := types.LogProcCli
		if opts.Proc != nil {
			proc = *opts.Proc
		}
		logLevel := settings.LogLevelFor(os.Getenv, settings.LogSettings{Logging: settings.LogLevelSettings{Level: types.LogLevel(settingsForLogLevel(manager).Logging.Level)}})
		logger = log.CreateLogger(types.LoggerOptions{File: log.LogFile(orchDir), Level: logLevel, Proc: proc}, types.LogContext{})
	}
	resolvedHost := opts.Host
	if resolvedHost == nil {
		osName := runtime.GOOS
		if osName == "windows" {
			osName = "win32"
		}
		osValue, err := host.HostOsOf(osName)
		if err != nil {
			osValue = host.HostOsCurrent()
		}
		release, _ := os.ReadFile("/proc/version")
		detected := host.DetectHost(osValue, string(release), os.Getenv("WSL_DISTRO_NAME"))
		value := types.Host{Os: types.HostOs(detected.Os), Wsl: detected.Wsl}
		resolvedHost = &value
	}
	return types.Services{OrchDir: orchDir, Settings: manager, Logger: logger, Host: *resolvedHost}
}

// DaemonServicesOf is orchd's services over a client's: the settings handler composed first, as the
// base layer every setting is served from, and the model catalogue orchd's root builds. Nothing below a
// root calls this.
func DaemonServicesOf(client types.Services, models types.ModelCatalogue) types.DaemonServices {
	handler := settings.CreateSettingsHandler(client.Settings, func(message string) {
		client.Logger.Warn("config.warning", log.Fields(map[string]any{"message": message}), nil)
	})
	return types.DaemonServices{
		OrchDir:         client.OrchDir,
		Logger:          client.Logger,
		Host:            client.Host,
		Settings:        settings.InstallSettingsView(client.Settings),
		SettingsHandler: handler,
		SettingsFor:     handler.ForProject,
		Models:          models,
	}
}
