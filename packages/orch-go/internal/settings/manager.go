package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// SettingsManagerOver creates a settings manager for one storage.
func SettingsManagerOver(storage SettingsStorage) types.SettingsManager {
	manager := &settingsManager{file: storage.File(), scope: types.InstallSettingsScope{}, storage: storage}
	manager.read = storage.Read
	manager.merged = func() (*types.OrchSettings, error) {
		manager.mu.Lock()
		defer manager.mu.Unlock()
		if manager.loaded {
			return cloneSettings(manager.current), nil
		}
		text, err := storage.Read()
		if err != nil {
			return nil, err
		}
		if text == nil {
			manager.loaded = true
			manager.current = nil
			return nil, nil
		}
		parsed, err := ParseSettingsText(*text, string(manager.file))
		if err != nil {
			return nil, err
		}
		value, err := SettingsFromFile(string(manager.file), parsed.Settings)
		if err != nil {
			return nil, err
		}
		manager.current = &value
		manager.loaded = true
		return cloneSettings(manager.current), nil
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
		manager.mu.Lock()
		manager.loaded = false
		manager.current = nil
		manager.mu.Unlock()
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

// ProjectViewSettingsManager creates a read-through manager that writes to the install file.
func ProjectViewSettingsManager(directory string, install types.SettingsManager) types.SettingsManager {
	manager := &settingsManager{file: install.File(), scope: types.ViewSettingsScope{Directory: directory, Install: install}}
	manager.read = func() (*string, error) { return install.Text(), nil }
	manager.update = install.Update
	manager.merged = func() (*types.OrchSettings, error) {
		base, err := install.CurrentOrNull()
		if err != nil || base == nil {
			return nil, err
		}
		project, err := ProjectSettings(directory, install, nil)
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
	encoded, err := json.Marshal(settings)
	if err != nil {
		panic(err)
	}
	var tuned types.TunedSettings
	if err := json.Unmarshal(encoded, &tuned); err != nil {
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
	m.mu.Lock()
	m.loaded = false
	m.current = nil
	m.mu.Unlock()
	if m.reload != nil {
		return m.reload()
	}
	return m.CurrentOrNull()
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
