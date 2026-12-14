package types

import "context"

// SettingsScope identifies which settings file a manager writes.
type SettingsScope interface {
	Kind() SettingsScopeKind
}

// SettingsScopeKind identifies a settings scope variant.
type SettingsScopeKind string

const (
	SettingsScopeKindInstall SettingsScopeKind = "install"
	SettingsScopeKindProject SettingsScopeKind = "project"
	SettingsScopeKindView    SettingsScopeKind = "view"
)

// Valid reports whether the settings-scope kind is declared.
func (v SettingsScopeKind) Valid() bool {
	return v == SettingsScopeKindInstall || v == SettingsScopeKindProject || v == SettingsScopeKindView
}

// InstallSettingsScope writes the install settings file.
type InstallSettingsScope struct{}

// Kind identifies the install settings scope.
func (InstallSettingsScope) Kind() SettingsScopeKind { return SettingsScopeKindInstall }

// ProjectSettingsScope writes a project settings file over its install settings.
type ProjectSettingsScope struct {
	Directory string          `json:"directory"`
	Install   SettingsManager `json:"-"`
}

// Kind identifies the project settings scope.
func (ProjectSettingsScope) Kind() SettingsScopeKind { return SettingsScopeKindProject }

// ViewSettingsScope reads merged project settings while writing the install settings file.
type ViewSettingsScope struct {
	Directory string          `json:"directory"`
	Install   SettingsManager `json:"-"`
}

// Kind identifies the view settings scope.
func (ViewSettingsScope) Kind() SettingsScopeKind { return SettingsScopeKindView }

// SettingsManager provides parsed settings for one process.
type SettingsManager interface {
	File() SettingsFilePath
	Scope() SettingsScope
	Current() (OrchSettings, error)
	CurrentOrNull() (*OrchSettings, error)
	Effective() TunedSettings
	Text() *string
	Reload() (*OrchSettings, error)
	Update(ctx context.Context, mutate func(current *string) string) error
}

// Services is everything a process is composed from.
type Services struct {
	OrchDir  OrchDir         `json:"orchDir"`
	Settings SettingsManager `json:"-"`
	Logger   Logger          `json:"-"`
	Host     Host            `json:"host"`
}

// InstallSettingsManager is orchd's view of the install file.
type InstallSettingsManager interface {
	File() SettingsFilePath
	Scope() SettingsScope
	Update(ctx context.Context, mutate func(current *string) string) error
	Current() (InstallSettings, error)
	CurrentOrNull() (*InstallSettings, error)
	Effective() TunedSettings
	Reload() (*InstallSettings, error)
}

// SettingsChangeKind is which settings changed: the install file, which every project's settings rest
// on, or one project directory's file.
type SettingsChangeKind string

const (
	SettingsChangeInstall SettingsChangeKind = "install"
	SettingsChangeProject SettingsChangeKind = "project"
)

// SettingsChange is one change a settings handler pushes. Directory is set for a project change.
type SettingsChange struct {
	Kind      SettingsChangeKind `json:"kind"`
	Directory string             `json:"directory,omitempty"`
}

// SettingsHandler is the base layer of orchd's runtime: settings held as state. It loads the install
// settings at start and holds each project's settings from the first time the project is asked for. A
// settings file's directory event is the one thing that changes that state; the new value takes effect
// at once and every subscriber is told. Nothing above it reads a settings file.
type SettingsHandler interface {
	// ForProject is the held settings of directory's project file over the install file. Nil: the
	// install file alone, every key, for a read that serves no one project.
	ForProject(directory *string) (ProjectSettings, error)
	// EditInstall is the install file's manager, for an edit of the file itself: its text as it
	// stands, and a write. A read of a setting goes through ForProject.
	EditInstall() SettingsManager
	// EditProject is directory's project file's manager, for an edit of that file: its text as it
	// stands, and a write. Nil where directory holds the install file, which has no project file.
	EditProject(directory string) (SettingsManager, error)
	// Subscribe hears every change after it has taken effect. It returns the unsubscribe.
	Subscribe(listener func(SettingsChange)) func()
	// FollowInstall follows the install file's directory events. orchd's root does it once; a
	// handler over in-memory settings never does.
	FollowInstall() error
	// Following reports whether the install file's events are followed.
	Following() bool
	// Reload loads every settings file now, as an edit would: `orch reload` asks for it. A settings
	// file that will not load is the error, when the install file is not followed.
	Reload() error
	// Stop ends every watch.
	Stop()
}

// DaemonServices contains the services orchd uses for install and project settings.
type DaemonServices struct {
	OrchDir         OrchDir                `json:"orchDir"`
	Logger          Logger                 `json:"-"`
	Host            Host                   `json:"host"`
	Settings        InstallSettingsManager `json:"-"`
	SettingsHandler SettingsHandler        `json:"-"`
	// SettingsFor is the handler's ForProject: the project file of directory over the install file,
	// as held. Nil: the install file alone.
	SettingsFor func(directory *string) (ProjectSettings, error) `json:"-"`
	Models      ModelCatalogue                                   `json:"-"`
}

// DaemonContext is what server code needs to reach orchd or a plexer.
type DaemonContext struct {
	OrchDir  OrchDir                `json:"orchDir"`
	Settings InstallSettingsManager `json:"-"`
	Logger   Logger                 `json:"-"`
}

// SettingsService contains the settings manager a command needs.
type SettingsService struct {
	Settings SettingsManager `json:"-"`
}

// DaemonClient is what a command needs to reach orchd.
type DaemonClient struct {
	OrchDir  OrchDir         `json:"orchDir"`
	Settings SettingsManager `json:"-"`
	Logger   Logger          `json:"-"`
}
