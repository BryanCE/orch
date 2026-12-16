// The settings `orch settings` reads and writes, held as a copy of the files orchd owns: this
// machine's, or with --host a linked host's. Every writer runs against the copy, as it runs
// against a file; `Save` then sends each changed file to orchd, which writes it.
package commands

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SettingsSession is one `orch settings` run's files.
type SettingsSession struct {
	// Registry declares the settings these files hold.
	Registry *settings.Registry
	// Host is the linked host whose files these are, or nil for this machine's.
	Host orchd.Optional[string]
	// Global is the global file every project inherits.
	Global types.SettingsManager
	// Local is the project file of the directory this runs in, or nil where there is none.
	Local types.SettingsManager
	// Shown is the settings in force here: the project's over the global file's, or the global file's alone.
	Shown types.SettingsManager
	// Save runs write against the copy, then has orchd write each file it changed. It returns the
	// writer's or orchd's refusal; the copy then holds what orchd holds.
	Save func(ctx context.Context, write func() error) error
}

// ProjectDirectoryOf is the project a client acts for: the directory its settings view reads, or nil in the global file's own.
func ProjectDirectoryOf(manager types.SettingsManager) *string {
	switch scope := manager.Scope().(type) {
	case types.ProjectSettingsScope:
		return &scope.Directory
	case types.ViewSettingsScope:
		return &scope.Directory
	case types.GlobalSettingsScope:
		return nil
	default:
		return nil
	}
}

type heldFile struct {
	storage *settings.HeldSettingsStorage
	// project is the project directory this file belongs to, or nil for the global file.
	project orchd.Optional[string]
}

// callTimeout is the timeout of a call that crosses to a linked host: the link's own, not a local one.
func callTimeout(services types.DaemonClient, linked bool) (*int64, error) {
	if !linked {
		return nil, nil
	}
	current, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	timeout := current.Links.DeliverTimeoutMS
	return &timeout, nil
}

// writeChanged has orchd write each file's change, the global file first.
func writeChanged(ctx context.Context, out *output.Output, services types.DaemonClient, host orchd.Optional[string], files []heldFile) error {
	for _, held := range files {
		change := held.storage.Change()
		if change == nil {
			continue
		}
		timeout, err := callTimeout(services, host.Set)
		if err != nil {
			return err
		}
		answer, err := CallDaemon(ctx, out, services, wire.SettingsWriteCall(wire.SettingsWriteParams{Host: host, Project: held.project, Base: change.Base, Next: change.Next}), types.WriteGovernance{}, timeout)
		if err != nil {
			held.storage.Settle(change.Base)
			return err
		}
		held.storage.Settle(orchd.Some(answer.Text))
		for _, path := range answer.Rewrote {
			if !host.Set {
				out.Print("rewrote " + path + "\n")
			} else {
				out.Print("rewrote " + path + " on " + host.Value + "\n")
			}
		}
	}
	return nil
}

// OpenSettingsSession reads the files from orchd: this machine's, or host's. project is the directory whose project file to read too, or nil for the global file alone.
func OpenSettingsSession(ctx context.Context, out *output.Output, reg *settings.Registry, services types.DaemonClient, host orchd.Optional[string], project *string) (SettingsSession, error) {
	// orchd rules on who writes; it knows a raw terminal as the human only once it has a row.
	if err := RegisterCaller(ctx, out, services); err != nil {
		return SettingsSession{}, err
	}
	timeout, err := callTimeout(services, host.Set)
	if err != nil {
		return SettingsSession{}, err
	}
	readParams := wire.SettingsReadParams{}
	if host.Set {
		readParams.Host = host.Value
	}
	if project != nil {
		readParams.Project = *project
	}
	read, err := CallDaemon(ctx, out, services, wire.SettingsReadCall(readParams), types.WriteGovernance{}, timeout)
	if err != nil {
		return SettingsSession{}, err
	}
	globalStorage := settings.InMemorySettingsStorage(read.Global.Text, types.SettingsFilePath(read.Global.File))
	global := settings.SettingsManagerOver(reg, globalStorage)
	files := []heldFile{{storage: globalStorage}}
	var local types.SettingsManager
	if read.Project != nil {
		projectStorage := settings.InMemorySettingsStorage(read.Project.Text, types.SettingsFilePath(read.Project.File))
		directory := read.Project.Directory
		local, err = settings.ProjectSettingsManager(reg, directory, global, func(types.SettingsFilePath) settings.SettingsStorage { return settings.LendStorage(projectStorage) })
		if err != nil {
			return SettingsSession{}, err
		}
		files = append(files, heldFile{storage: projectStorage, project: orchd.Some(directory)})
	}
	var shown types.SettingsManager = global
	if local != nil {
		shown = local
	}
	return SettingsSession{
		Registry: reg,
		Host:     read.Host,
		Global:   global,
		Local:    local,
		Shown:    shown,
		Save: func(ctx context.Context, write func() error) error {
			if err := write(); err != nil {
				for _, held := range files {
					if change := held.storage.Change(); change != nil {
						held.storage.Settle(change.Base)
					}
				}
				return err
			}
			return writeChanged(ctx, out, services, read.Host, files)
		},
	}, nil
}
