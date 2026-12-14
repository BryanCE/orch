package settings

import (
	"context"
	"errors"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type settingsManager struct {
	file    types.SettingsFilePath
	scope   types.SettingsScope
	storage SettingsStorage
	read    func() (*string, error)
	merged  func() (*types.OrchSettings, error)
	update  func(context.Context, func(*string) string) error
	reload  func() (*types.OrchSettings, error)

	mu      sync.Mutex
	loaded  bool
	current *types.OrchSettings
}

// SettingsManagerOver creates a settings manager for one storage. One parse until Reload. A malformed
// file is an error from CurrentOrNull every time it is asked, never held, so the next call after a fix
// succeeds. A Reload that meets a malformed file is the error, and the value held before stays.
func SettingsManagerOver(storage SettingsStorage) types.SettingsManager {
	manager := &settingsManager{file: storage.File(), scope: types.InstallSettingsScope{}, storage: storage}
	manager.read = storage.Read
	load := func() (*types.OrchSettings, error) {
		text, err := storage.Read()
		if err != nil || text == nil {
			return nil, err
		}
		parsed, err := ParseSettingsText(*text, string(manager.file))
		if err != nil {
			return nil, err
		}
		value, err := SettingsFromFile(string(manager.file), parsed.Settings)
		if err != nil {
			return nil, err
		}
		return &value, nil
	}
	manager.merged = func() (*types.OrchSettings, error) {
		manager.mu.Lock()
		defer manager.mu.Unlock()
		if !manager.loaded {
			value, err := load()
			if err != nil {
				return nil, err
			}
			manager.current = value
			manager.loaded = true
		}
		return cloneSettings(manager.current), nil
	}
	manager.reload = func() (*types.OrchSettings, error) {
		value, err := load()
		if err != nil {
			return nil, err
		}
		manager.mu.Lock()
		manager.current = value
		manager.loaded = true
		manager.mu.Unlock()
		return cloneSettings(value), nil
	}
	manager.update = func(_ context.Context, mutate func(*string) string) error {
		text, err := storage.Read()
		if err != nil {
			return err
		}
		defaults := SettingsDefaults().Lock
		policy := SettingsLockPolicy{Retries: int(defaults.Retries), IntervalMs: defaults.IntervalMs, StaleMs: defaults.StaleMs}
		if text != nil {
			if parsed, parseErr := ParseSettingsText(*text, string(manager.file)); parseErr == nil {
				if value, valueErr := SettingsFromFile(string(manager.file), parsed.Settings); valueErr == nil {
					policy = SettingsLockPolicy{Retries: int(value.Lock.Retries), IntervalMs: value.Lock.IntervalMS, StaleMs: value.Lock.StaleMS}
				}
			}
		}
		err = storage.WithLock(policy, func(current *string) (string, error) { return mutate(current), nil })
		if err != nil {
			return err
		}
		manager.forget()
		return nil
	}
	return manager
}

// FileSettingsManager creates a manager for the install settings file.
func FileSettingsManager(orchDir types.OrchDir) types.SettingsManager {
	return SettingsManagerOver(FileSettingsStorage(orchDir))
}

// InMemorySettingsManager creates a manager that reads and writes settings without touching a file.
func InMemorySettingsManager(text *string, file types.SettingsFilePath) types.SettingsManager {
	return SettingsManagerOver(InMemorySettingsStorage(text, file))
}

// ProjectSettingsManager creates a manager for one project's settings file over its install's.
func ProjectSettingsManager(directory string, install types.SettingsManager, storageOf ...func(file types.SettingsFilePath) SettingsStorage) (types.SettingsManager, error) {
	resolved, err := ProjectFilePath(directory, install)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		return nil, fmt.Errorf("%s is the directory that holds %s, so it has no project file. Write the install file.", directory, install.File())
	}
	makeStorage := ProjectSettingsStorage
	if len(storageOf) > 0 && storageOf[0] != nil {
		makeStorage = storageOf[0]
	}
	storage := makeStorage(ProjectSettingsPath(*resolved))
	manager := &settingsManager{file: storage.File(), scope: types.ProjectSettingsScope{Directory: directory, Install: install}, storage: storage}
	manager.read = storage.Read
	manager.merged = func() (*types.OrchSettings, error) {
		base, err := install.CurrentOrNull()
		if err != nil || base == nil {
			return nil, err
		}
		project, err := ProjectSettings(directory, install, func(string) (*string, error) { return storage.Read() })
		if err != nil {
			return nil, err
		}
		return &project.Settings, nil
	}
	manager.reload = func() (*types.OrchSettings, error) {
		if _, err := install.Reload(); err != nil {
			return nil, err
		}
		return manager.merged()
	}
	manager.update = func(ctx context.Context, mutate func(*string) string) error {
		current, err := install.Current()
		if err != nil {
			return err
		}
		lock := current.Lock
		policy := SettingsLockPolicy{Retries: int(lock.Retries), IntervalMs: lock.IntervalMS, StaleMs: lock.StaleMS}
		return storage.WithLock(policy, func(text *string) (string, error) { return mutate(text), nil })
	}
	return manager, nil
}

// ProjectViewSettingsManager creates the settings of a process that acts for one project, the CLI or an
// agent's own process: a read gives the merged settings of directory, read once and held until Reload or
// a write; a write goes to the install file.
func ProjectViewSettingsManager(directory string, install types.SettingsManager) types.SettingsManager {
	manager := &settingsManager{file: install.File(), scope: types.ViewSettingsScope{Directory: directory, Install: install}}
	manager.read = func() (*string, error) { return install.Text(), nil }
	manager.update = func(ctx context.Context, mutate func(*string) string) error {
		if err := install.Update(ctx, mutate); err != nil {
			return err
		}
		manager.forget()
		return nil
	}
	manager.merged = func() (*types.OrchSettings, error) {
		base, err := install.CurrentOrNull()
		if err != nil || base == nil {
			return nil, err
		}
		manager.mu.Lock()
		defer manager.mu.Unlock()
		if !manager.loaded {
			project, err := ProjectSettings(directory, install, nil)
			if err != nil {
				return nil, err
			}
			manager.current = &project.Settings
			manager.loaded = true
		}
		return cloneSettings(manager.current), nil
	}
	manager.reload = func() (*types.OrchSettings, error) {
		if _, err := install.Reload(); err != nil {
			return nil, err
		}
		manager.forget()
		return manager.merged()
	}
	return manager
}

// InstallManagerOf returns the install file's own manager behind a manager.
func InstallManagerOf(settings types.SettingsManager) types.SettingsManager {
	switch scope := settings.Scope().(type) {
	case types.ProjectSettingsScope:
		return scope.Install
	case *types.ProjectSettingsScope:
		return scope.Install
	case types.ViewSettingsScope:
		return scope.Install
	case *types.ViewSettingsScope:
		return scope.Install
	default:
		return settings
	}
}

// forget drops the held value, so the next read loads it again.
func (m *settingsManager) forget() {
	m.mu.Lock()
	m.loaded = false
	m.current = nil
	m.mu.Unlock()
}

func (m *settingsManager) File() types.SettingsFilePath { return m.file }
func (m *settingsManager) Scope() types.SettingsScope   { return m.scope }

func (m *settingsManager) CurrentOrNull() (*types.OrchSettings, error) {
	return m.merged()
}

func (m *settingsManager) Current() (types.OrchSettings, error) {
	settings, err := m.CurrentOrNull()
	if err != nil {
		return types.OrchSettings{}, err
	}
	if settings == nil {
		return types.OrchSettings{}, errors.New(AbsentSettingsMessage(string(m.file)))
	}
	return *settings, nil
}

func (m *settingsManager) Effective() types.TunedSettings {
	settings, err := m.CurrentOrNull()
	if err != nil {
		panic(err)
	}
	if settings == nil {
		return SettingsDefaults()
	}
	tuned, err := orchjson.Reshape[types.TunedSettings](settings)
	if err != nil {
		panic(err)
	}
	return tuned
}

func (m *settingsManager) Text() *string {
	text, err := m.read()
	if err != nil {
		panic(err)
	}
	return text
}

func (m *settingsManager) Reload() (*types.OrchSettings, error) {
	return m.reload()
}

func (m *settingsManager) Update(ctx context.Context, mutate func(current *string) string) error {
	return m.update(ctx, mutate)
}

func cloneSettings(value *types.OrchSettings) *types.OrchSettings {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

// InstallSettingsOf is the install keys of the settings orchd holds: what orchd reads of the install file
// alone.
func InstallSettingsOf(value types.OrchSettings) types.InstallSettings {
	return types.InstallSettings{
		Runtime: value.Runtime,
		Enabled: value.Enabled,
		Fleet: types.InstallSettingsFleet{
			MaxAgentsTotal:    value.Fleet.MaxAgentsTotal,
			MaxAgentsPerSpace: value.Fleet.MaxAgentsPerSpace,
			MinFreeMemoryMB:   value.Fleet.MinFreeMemoryMB,
			CrossSpace:        value.Fleet.CrossSpace,
		},
		Mail:           value.Mail,
		Queue:          value.Queue,
		Retention:      value.Retention,
		Logging:        value.Logging,
		Timeouts:       value.Timeouts,
		Servers:        value.Servers,
		Notify:         value.Notify,
		Notification:   value.Notification,
		Agents:         value.Agents,
		DeniedCommands: value.DeniedCommands,
		SettingsFile:   value.SettingsFile,
		Project:        value.Project,
		Hosts:          value.Hosts,
		Links:          value.Links,
		Spaces:         value.Spaces,
		Daemon:         value.Daemon,
		Pty:            value.Pty,
		Attach:         value.Attach,
		Doctor:         value.Doctor,
		Grants:         value.Grants,
		Update:         value.Update,
		Tiling:         value.Tiling,
		Counts:         value.Counts,
		Monitor:        value.Monitor,
		MonitorTool:    value.MonitorTool,
		GatedCommands:  value.GatedCommands,
		Questions:      value.Questions,
		Skills:         value.Skills,
	}
}

// installSettingsView is a process's settings manager as orchd reads it: the install keys of what the
// manager holds.
type installSettingsView struct {
	types.SettingsManager
}

func (m installSettingsView) Current() (types.InstallSettings, error) {
	value, err := m.SettingsManager.Current()
	if err != nil {
		return types.InstallSettings{}, err
	}
	return InstallSettingsOf(value), nil
}

func (m installSettingsView) CurrentOrNull() (*types.InstallSettings, error) {
	value, err := m.SettingsManager.CurrentOrNull()
	if err != nil || value == nil {
		return nil, err
	}
	install := InstallSettingsOf(*value)
	return &install, nil
}

func (m installSettingsView) Reload() (*types.InstallSettings, error) {
	value, err := m.SettingsManager.Reload()
	if err != nil || value == nil {
		return nil, err
	}
	install := InstallSettingsOf(*value)
	return &install, nil
}

// InstallSettingsView is a process's settings manager as orchd reads it: the install keys alone.
func InstallSettingsView(manager types.SettingsManager) types.InstallSettingsManager {
	return installSettingsView{manager}
}
