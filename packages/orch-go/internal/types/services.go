package types

import (
	"context"
	"os/exec"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// SettingsScope identifies which settings file a manager writes.
type SettingsScope interface {
	Kind() settingsScopeKind
	isSettingsScope()
}

// settingsScopeKind identifies a settings scope variant.
type settingsScopeKind string

const (
	settingsScopeKindGlobal  settingsScopeKind = "global"
	SettingsScopeKindProject settingsScopeKind = "project"
	SettingsScopeKindView    settingsScopeKind = "view"
)

// GlobalSettingsScope writes the global settings file.
type GlobalSettingsScope struct{}

// Kind identifies the global settings scope.
func (GlobalSettingsScope) Kind() settingsScopeKind { return settingsScopeKindGlobal }
func (GlobalSettingsScope) isSettingsScope()        {}

// ProjectSettingsScope writes a project settings file over its global settings.
type ProjectSettingsScope struct {
	Directory string          `json:"directory"`
	Global    SettingsManager `json:"-"`
}

// Kind identifies the project settings scope.
func (ProjectSettingsScope) Kind() settingsScopeKind { return SettingsScopeKindProject }
func (ProjectSettingsScope) isSettingsScope()        {}

// ViewSettingsScope reads merged project settings while writing the global settings file.
type ViewSettingsScope struct {
	Directory string          `json:"directory"`
	Global    SettingsManager `json:"-"`
}

// Kind identifies the view settings scope.
func (ViewSettingsScope) Kind() settingsScopeKind { return SettingsScopeKindView }
func (ViewSettingsScope) isSettingsScope()        {}

// SettingsManager provides parsed settings for one process.
type SettingsManager interface {
	File() SettingsFilePath
	Scope() SettingsScope
	Current() (OrchSettings, error)
	CurrentOrNull() (*OrchSettings, error)
	Effective() TunedSettings
	Timeouts() (OrchSettingsTimeouts, error)
	Text() (orchd.Optional[string], error)
	Reload() (*OrchSettings, error)
	Update(ctx context.Context, mutate func(current orchd.Optional[string]) (string, error)) error
}

// Services is everything a process is composed from.
type Services struct {
	Start    func(context.Context, string, ...string) *exec.Cmd `json:"-"`
	OrchDir  OrchDir                                            `json:"orchDir"`
	Settings SettingsManager                                    `json:"-"`
	Logger   Logger                                             `json:"-"`
	Host     Host                                               `json:"host"`
	// Now is the one clock of the process: CreateServices sets it at the root.
	Now func() time.Time `json:"-"`
	// Getenv and Environ are the process's environment, as the root's machine.Facts read it.
	Getenv  func(string) string `json:"-"`
	Environ func() []string     `json:"-"`
}

// GlobalSettingsManager is orchd's view of the global file.
type GlobalSettingsManager interface {
	File() SettingsFilePath
	Scope() SettingsScope
	Update(ctx context.Context, mutate func(current orchd.Optional[string]) (string, error)) error
	Current() (GlobalSettings, error)
	CurrentOrNull() (*GlobalSettings, error)
	Effective() TunedSettings
	Reload() (*GlobalSettings, error)
}

// settingsChangeKind is which settings changed: the global file, which every project's settings rest
// on, or one project directory's file.
type settingsChangeKind string

const (
	SettingsChangeGlobal  settingsChangeKind = "global"
	SettingsChangeProject settingsChangeKind = "project"
)

// SettingsChange is one change a settings handler pushes. Directory is set for a project change.
type SettingsChange struct {
	Kind      settingsChangeKind `json:"kind"`
	Directory string             `json:"directory,omitempty"`
}

// SettingsHandler is the base layer of orchd's runtime: settings held as state. It loads the global
// settings at start and holds each project's settings from the first time the project is asked for. A
// settings file's directory event is the one thing that changes that state; the new value takes effect
// at once and every subscriber is told. Nothing above it reads a settings file.
type SettingsHandler struct {
	// ForProject is the held settings of directory's project file over the global file. Nil: the
	// global file alone, every key, for a read that serves no one project.
	ForProject func(directory orchd.Optional[string]) (ProjectSettings, error)
	// EditGlobal is the global file's manager, for an edit of the file itself: its text as it
	// stands, and a write. A read of a setting goes through ForProject.
	EditGlobal func() SettingsManager
	// EditProject is directory's project file's manager, for an edit of that file: its text as it
	// stands, and a write. Nil where directory holds the global file, which has no project file.
	EditProject func(directory string) (SettingsManager, error)
	// Subscribe hears every change after it has taken effect. It returns the unsubscribe.
	Subscribe func(listener func(SettingsChange)) func()
	// FollowGlobal follows the global file's directory events. orchd's root does it once; a
	// handler over in-memory settings never does.
	FollowGlobal func() error
	// Following reports whether the global file's events are followed.
	Following func() bool
	// Reload loads every settings file now, as an edit would: `orch reload` asks for it. A settings
	// file that will not load is the error, when the global file is not followed.
	Reload func() error
	// Stop ends every watch.
	Stop func()
}

// DaemonServices contains the services orchd uses for global and project settings.
type DaemonServices struct {
	OrchDir         OrchDir               `json:"orchDir"`
	Logger          Logger                `json:"-"`
	Host            Host                  `json:"host"`
	Settings        GlobalSettingsManager `json:"-"`
	SettingsHandler *SettingsHandler      `json:"-"`
	// SettingsFor is the handler's ForProject: the project file of directory over the global file,
	// as held. Nil: the global file alone.
	SettingsFor func(directory orchd.Optional[string]) (ProjectSettings, error) `json:"-"`
	Models      ModelCatalogue                                                  `json:"-"`
	// Now is the one clock of the process, as the root built it.
	Now func() time.Time `json:"-"`
}

// GlobalSettings is every key of the global file alone: for an orchd read that serves no one project.
func (services DaemonServices) GlobalSettings() (OrchSettings, error) {
	project, err := services.SettingsFor(orchd.Optional[string]{})
	return project.Settings, err
}

// DaemonContext is what server code needs to reach orchd or a plexer.
type DaemonContext struct {
	OrchDir  OrchDir               `json:"orchDir"`
	Settings GlobalSettingsManager `json:"-"`
	Logger   Logger                `json:"-"`
	// Now is orchd's one clock: every record server code stamps reads it.
	Now func() time.Time `json:"-"`
}

// DaemonClient is what a command needs to reach orchd.
type DaemonClient struct {
	Start    func(context.Context, string, ...string) *exec.Cmd `json:"-"`
	OrchDir  OrchDir                                            `json:"orchDir"`
	Settings SettingsManager                                    `json:"-"`
	Logger   Logger                                             `json:"-"`
	Now      func() time.Time                                   `json:"-"`
	Getenv   func(string) string                                `json:"-"`
	Environ  func() []string                                    `json:"-"`
}
