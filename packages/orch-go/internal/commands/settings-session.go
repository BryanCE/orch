// The settings `orch settings` reads and writes, held as a copy of the files orchd owns: this
// machine's, or with --host a linked host's. Every writer runs against the copy, as it runs
// against a file; `Save` then sends each changed file to orchd, which writes it.
package commands

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SettingsSession is one `orch settings` run's files.
type SettingsSession struct {
	// Host is the linked host whose files these are, or nil for this machine's.
	Host *string
	// Install is the install file every project inherits.
	Install types.SettingsManager
	// Local is the project file of the directory this runs in, or nil where there is none.
	Local types.SettingsManager
	// Shown is the settings in force here: the project's over the install's, or the install's alone.
	Shown types.SettingsManager
	// Save runs write against the copy, then has orchd write each file it changed. It returns the
	// writer's or orchd's refusal; the copy then holds what orchd holds.
	Save func(ctx context.Context, write func() error) error
}

// ProjectDirectoryOf is the project a client acts for: the directory its settings view reads, or nil in the install's own.
func ProjectDirectoryOf(manager types.SettingsManager) *string {
	switch scope := manager.Scope().(type) {
	case types.ProjectSettingsScope:
		return &scope.Directory
	case types.ViewSettingsScope:
		return &scope.Directory
	default:
		return nil
	}
}

type heldFile struct {
	storage settings.HeldSettingsStorage
	// project is the project directory this file belongs to, or nil for the install file.
	project *string
}

// callTimeout is the timeout of a call that crosses to a linked host: the link's own, not a local one.
func callTimeout(services types.DaemonClient, host *string) (*int64, error) {
	if host == nil {
		return nil, nil
	}
	current, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	timeout := current.Links.DeliverTimeoutMS
	return &timeout, nil
}

// writeChanged has orchd write each file's change, the install file first.
func writeChanged(ctx context.Context, services types.DaemonClient, host *string, files []heldFile) error {
	for _, held := range files {
		change := held.storage.Change()
		if change == nil {
			continue
		}
		timeout, err := callTimeout(services, host)
		if err != nil {
			return err
		}
		answer, err := CallDaemon[wire.SettingsWriteResult](ctx, services, "settings-write", map[string]any{"host": host, "project": held.project, "base": change.Base, "next": change.Next}, types.WriteGovernance{}, timeout)
		if err != nil {
			held.storage.Settle(change.Base)
			return err
		}
		held.storage.Settle(&answer.Text)
		for _, path := range answer.Rewrote {
			if host == nil {
				writeText("rewrote " + path + "\n")
			} else {
				writeText("rewrote " + path + " on " + *host + "\n")
			}
		}
	}
	return nil
}

// OpenSettingsSession reads the files from orchd: this machine's, or host's. project is the directory whose project file to read too, or nil for the install file alone.
func OpenSettingsSession(ctx context.Context, services types.DaemonClient, host *string, project *string) (SettingsSession, error) {
	// orchd rules on who writes; it knows a raw terminal as the human only once it has a row.
	if err := RegisterCaller(ctx, types.Services{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger}); err != nil {
		return SettingsSession{}, err
	}
	params := map[string]any{}
	if host != nil {
		params["host"] = *host
	}
	if project != nil {
		params["project"] = *project
	}
	timeout, err := callTimeout(services, host)
	if err != nil {
		return SettingsSession{}, err
	}
	read, err := CallDaemon[wire.SettingsReadResult](ctx, services, "settings-read", params, types.WriteGovernance{}, timeout)
	if err != nil {
		return SettingsSession{}, err
	}
	installStorage := settings.InMemorySettingsStorage(read.Install.Text, settings.ReportedSettingsPath(read.Install.File))
	install := settings.SettingsManagerOver(installStorage)
	files := []heldFile{{storage: installStorage, project: nil}}
	var local types.SettingsManager
	if read.Project != nil {
		projectStorage := settings.InMemorySettingsStorage(read.Project.Text, settings.ReportedSettingsPath(read.Project.File))
		directory := read.Project.Directory
		local, err = settings.ProjectSettingsManager(directory, install, func(types.SettingsFilePath) settings.SettingsStorage { return projectStorage })
		if err != nil {
			return SettingsSession{}, err
		}
		files = append(files, heldFile{storage: projectStorage, project: &directory})
	}
	shown := install
	if local != nil {
		shown = local
	}
	return SettingsSession{
		Host:    read.Host,
		Install: install,
		Local:   local,
		Shown:   shown,
		Save: func(ctx context.Context, write func() error) error {
			if err := write(); err != nil {
				for _, held := range files {
					if change := held.storage.Change(); change != nil {
						held.storage.Settle(change.Base)
					}
				}
				return err
			}
			return writeChanged(ctx, services, read.Host, files)
		},
	}, nil
}
