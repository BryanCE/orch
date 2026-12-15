package settings

import (
	"context"
	"errors"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// snapshot is one load of the settings: the settings as read, and their tuned form, converted once.
type snapshot struct {
	settings *types.OrchSettings
	tuned    types.TunedSettings
}

func (m *settingsManager) snapshotOf(settings *types.OrchSettings) (snapshot, error) {
	if settings == nil {
		return snapshot{tuned: m.registry.Defaults()}, nil
	}
	tuned, err := orchjson.Reshape[types.TunedSettings](settings)
	if err != nil {
		return snapshot{}, err
	}
	return snapshot{settings: settings, tuned: tuned}, nil
}

type settingsManager struct {
	file     types.SettingsFilePath
	scope    types.SettingsScope
	storage  SettingsStorage
	registry *Registry
	read     func() (*string, error)
	load     func() (*types.OrchSettings, error)
	update   func(context.Context, func(*string) (string, error)) error

	// reloadFirst reloads the global file under a project manager or a view; nil for the global manager.
	reloadFirst func() error
	// holds keeps a loaded snapshot until Reload, Update or forget; holdsAbsence keeps a snapshot of an absent file too.
	holds        bool
	holdsAbsence bool

	mu   sync.Mutex
	held *snapshot
	good *snapshot
}

// SettingsManagerOver creates a settings manager for one storage. One parse until Reload. A malformed
// file is an error from CurrentOrNull every time it is asked, never held, so the next call after a fix
// succeeds. A Reload that meets a malformed file is the error, and the value held before stays.
func SettingsManagerOver(reg *Registry, storage SettingsStorage) types.SettingsManager {
	manager := &settingsManager{file: storage.File(), scope: types.GlobalSettingsScope{}, storage: storage, registry: reg, holds: true, holdsAbsence: true}
	manager.read = storage.Read
	manager.load = func() (*types.OrchSettings, error) {
		text, err := storage.Read()
		if err != nil || text == nil {
			return nil, err
		}
		parsed, err := parseSettingsText(reg, *text, string(manager.file))
		if err != nil {
			return nil, err
		}
		value, err := SettingsFromFile(string(manager.file), parsed.Settings)
		if err != nil {
			return nil, err
		}
		return &value, nil
	}
	manager.update = func(_ context.Context, mutate func(*string) (string, error)) error {
		text, err := storage.Read()
		if err != nil {
			return err
		}
		defaults := manager.registry.Defaults().Lock
		policy := settingsLockPolicy{Retries: int(defaults.Retries), IntervalMs: defaults.IntervalMs, StaleMs: defaults.StaleMs}
		if text != nil {
			if parsed, parseErr := parseSettingsText(reg, *text, string(manager.file)); parseErr == nil {
				if value, valueErr := SettingsFromFile(string(manager.file), parsed.Settings); valueErr == nil {
					policy = settingsLockPolicy{Retries: int(value.Lock.Retries), IntervalMs: value.Lock.IntervalMS, StaleMs: value.Lock.StaleMS}
				}
			}
		}
		err = storage.WithLock(policy, mutate)
		if err != nil {
			return err
		}
		manager.forget()
		return nil
	}
	return manager
}

// FileSettingsManager creates a manager for the global settings file.
func FileSettingsManager(reg *Registry, orchDir types.OrchDir) types.SettingsManager {
	return SettingsManagerOver(reg, fileSettingsStorage(orchDir))
}

// InMemorySettingsManager creates a manager that reads and writes settings without touching a file.
func InMemorySettingsManager(reg *Registry, text *string, file types.SettingsFilePath) types.SettingsManager {
	return SettingsManagerOver(reg, InMemorySettingsStorage(text, file))
}

// ProjectSettingsManager creates a manager for one project's settings file over its global file's.
func ProjectSettingsManager(reg *Registry, directory string, global types.SettingsManager, storageOf ...func(file types.SettingsFilePath) SettingsStorage) (types.SettingsManager, error) {
	resolved, err := projectFilePath(directory, global)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		return nil, fmt.Errorf("%s is the directory that holds %s, so it has no project file. Write the global file.", directory, global.File())
	}
	makeStorage := projectSettingsStorage
	if len(storageOf) > 0 && storageOf[0] != nil {
		makeStorage = storageOf[0]
	}
	storage := makeStorage(projectSettingsPath(*resolved))
	manager := &settingsManager{file: storage.File(), scope: types.ProjectSettingsScope{Directory: directory, Global: global}, storage: storage, registry: reg}
	manager.read = storage.Read
	manager.reloadFirst = reloaderOf(global)
	manager.load = mergedLoaderOf(reg, directory, global, func(string) (*string, error) { return storage.Read() })
	manager.update = func(ctx context.Context, mutate func(*string) (string, error)) error {
		current, err := global.Current()
		if err != nil {
			return err
		}
		lock := current.Lock
		policy := settingsLockPolicy{Retries: int(lock.Retries), IntervalMs: lock.IntervalMS, StaleMs: lock.StaleMS}
		return storage.WithLock(policy, mutate)
	}
	return manager, nil
}

// ProjectViewSettingsManager creates the settings of a process that acts for one project, the CLI or an
// agent's own process: a read gives the merged settings of directory, read once and held until Reload or
// a write; a write goes to the global file.
func ProjectViewSettingsManager(reg *Registry, directory string, global types.SettingsManager) types.SettingsManager {
	manager := &settingsManager{file: global.File(), scope: types.ViewSettingsScope{Directory: directory, Global: global}, registry: reg, holds: true}
	manager.read = global.Text
	manager.reloadFirst = reloaderOf(global)
	manager.update = func(ctx context.Context, mutate func(*string) (string, error)) error {
		if err := global.Update(ctx, mutate); err != nil {
			return err
		}
		manager.forget()
		return nil
	}
	manager.load = mergedLoaderOf(reg, directory, global, ReadProjectFile)
	return manager
}

// reloaderOf reloads the global file a project manager or a view reads under.
func reloaderOf(global types.SettingsManager) func() error {
	return func() error {
		_, err := global.Reload()
		return err
	}
}

// mergedLoaderOf loads the settings of directory over the global file's: absent while the global file is.
func mergedLoaderOf(reg *Registry, directory string, global types.SettingsManager, read func(string) (*string, error)) func() (*types.OrchSettings, error) {
	return func() (*types.OrchSettings, error) {
		base, err := global.CurrentOrNull()
		if err != nil || base == nil {
			return nil, err
		}
		project, err := ProjectSettings(reg, directory, global, read)
		if err != nil {
			return nil, err
		}
		return &project.Settings, nil
	}
}

// GlobalManagerOf returns the global file's own manager behind a manager.
func GlobalManagerOf(settings types.SettingsManager) types.SettingsManager {
	switch scope := settings.Scope().(type) {
	case types.ProjectSettingsScope:
		return scope.Global
	case *types.ProjectSettingsScope:
		return scope.Global
	case types.ViewSettingsScope:
		return scope.Global
	case *types.ViewSettingsScope:
		return scope.Global
	default:
		return settings
	}
}

// forget drops the held snapshot, so the next read loads it again.
func (m *settingsManager) forget() {
	m.mu.Lock()
	m.held = nil
	m.mu.Unlock()
}

// loadLocked loads, converts and remembers one snapshot as the last good one; the caller holds the lock.
func (m *settingsManager) loadLocked() (snapshot, error) {
	settings, err := m.load()
	if err != nil {
		return snapshot{}, err
	}
	loaded, err := m.snapshotOf(settings)
	if err != nil {
		return snapshot{}, err
	}
	m.good = &loaded
	if m.holds && (settings != nil || m.holdsAbsence) {
		m.held = &loaded
	}
	return loaded, nil
}

// snapshot gives the held snapshot, or loads one.
func (m *settingsManager) snapshot() (snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.held != nil {
		return *m.held, nil
	}
	return m.loadLocked()
}

func (m *settingsManager) File() types.SettingsFilePath { return m.file }
func (m *settingsManager) Scope() types.SettingsScope   { return m.scope }

func (m *settingsManager) CurrentOrNull() (*types.OrchSettings, error) {
	loaded, err := m.snapshot()
	if err != nil {
		return nil, err
	}
	return cloneSettings(loaded.settings), nil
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

// Effective cannot fail: the tuned settings of the current snapshot, else of the last good one, else the defaults.
func (m *settingsManager) Effective() types.TunedSettings {
	if loaded, err := m.snapshot(); err == nil {
		return loaded.tuned
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.good != nil {
		return m.good.tuned
	}
	return m.registry.Defaults()
}

// Timeouts is the timeouts of the settings file, or the defaults when no file is written.
func (m *settingsManager) Timeouts() (types.OrchSettingsTimeouts, error) {
	current, err := m.CurrentOrNull()
	if err != nil {
		return types.OrchSettingsTimeouts{}, err
	}
	if current == nil {
		return m.registry.timeouts, nil
	}
	return current.Timeouts, nil
}

func (m *settingsManager) Text() (*string, error) {
	return m.read()
}

func (m *settingsManager) Reload() (*types.OrchSettings, error) {
	if m.reloadFirst != nil {
		if err := m.reloadFirst(); err != nil {
			return nil, err
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	loaded, err := m.loadLocked()
	if err != nil {
		return nil, err
	}
	return cloneSettings(loaded.settings), nil
}

func (m *settingsManager) Update(ctx context.Context, mutate func(current *string) (string, error)) error {
	return m.update(ctx, mutate)
}

func cloneSettings(value *types.OrchSettings) *types.OrchSettings {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

// GlobalSettingsOf is the global keys of the settings orchd holds: what orchd reads of the global file
// alone.
func GlobalSettingsOf(value types.OrchSettings) types.GlobalSettings {
	return types.GlobalSettings{
		Runtime: value.Runtime,
		Enabled: value.Enabled,
		Fleet: types.GlobalSettingsFleet{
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

// globalSettingsView is a process's settings manager as orchd reads it: the global keys of what the
// manager holds.
type globalSettingsView struct {
	types.SettingsManager
}

func (m globalSettingsView) Current() (types.GlobalSettings, error) {
	value, err := m.SettingsManager.Current()
	if err != nil {
		return types.GlobalSettings{}, err
	}
	return GlobalSettingsOf(value), nil
}

func (m globalSettingsView) CurrentOrNull() (*types.GlobalSettings, error) {
	value, err := m.SettingsManager.CurrentOrNull()
	if err != nil || value == nil {
		return nil, err
	}
	global := GlobalSettingsOf(*value)
	return &global, nil
}

func (m globalSettingsView) Reload() (*types.GlobalSettings, error) {
	value, err := m.SettingsManager.Reload()
	if err != nil || value == nil {
		return nil, err
	}
	global := GlobalSettingsOf(*value)
	return &global, nil
}

// GlobalSettingsView is a process's settings manager as orchd reads it: the global keys alone.
func GlobalSettingsView(manager types.SettingsManager) types.GlobalSettingsManager {
	return globalSettingsView{manager}
}
