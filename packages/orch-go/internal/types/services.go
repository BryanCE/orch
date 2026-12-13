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

// DaemonServices contains the services orchd uses for install and project settings.
type DaemonServices struct {
	OrchDir     OrchDir                                          `json:"orchDir"`
	Logger      Logger                                           `json:"-"`
	Host        Host                                             `json:"host"`
	Settings    InstallSettingsManager                           `json:"-"`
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
