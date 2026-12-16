package settings

import (
	"context"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// snapshot is one load of the settings: the settings as read, and their tuned form, converted once.
type snapshot struct {
	settings *types.OrchSettings
	tuned    types.TunedSettings
}

func (m *Manager) snapshotOf(settings *types.OrchSettings) snapshot {
	if settings == nil {
		return snapshot{tuned: m.registry.Defaults()}
	}
	return snapshot{settings: settings, tuned: tunedOf(settings)}
}

// Manager is a settings manager over one file: the global file, a project file over it, or a project view.
type Manager struct {
	file     types.SettingsFilePath
	scope    types.SettingsScope
	storage  SettingsStorage
	registry *Registry
	read     func() (orchd.Optional[string], error)
	load     func() (*types.OrchSettings, error)
	update   func(context.Context, func(orchd.Optional[string]) (string, error)) error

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
func SettingsManagerOver(reg *Registry, source storageOperations) *Manager {
	storage := LendStorage(source)
	manager := &Manager{file: storage.file(), scope: types.GlobalSettingsScope{}, storage: storage, registry: reg, holds: true, holdsAbsence: true}
	manager.read = storage.read
	manager.load = func() (*types.OrchSettings, error) {
		text, err := storage.read()
		if err != nil || !text.Set {
			return nil, err
		}
		parsed, err := parseSettingsText(reg, text.Value, string(manager.file))
		if err != nil {
			return nil, err
		}
		value, err := SettingsFromFile(string(manager.file), parsed.settings)
		if err != nil {
			return nil, err
		}
		return &value, nil
	}
	manager.update = func(_ context.Context, mutate func(orchd.Optional[string]) (string, error)) error {
		text, err := storage.read()
		if err != nil {
			return err
		}
		defaults := manager.registry.Defaults().Lock
		policy := settingsLockPolicy{Retries: int(defaults.Retries), IntervalMs: defaults.IntervalMs, StaleMs: defaults.StaleMs}
		if text.Set {
			if parsed, parseErr := parseSettingsText(reg, text.Value, string(manager.file)); parseErr == nil {
				if value, valueErr := SettingsFromFile(string(manager.file), parsed.settings); valueErr == nil {
					policy = settingsLockPolicy{Retries: int(value.Lock.Retries), IntervalMs: value.Lock.IntervalMS, StaleMs: value.Lock.StaleMS}
				}
			}
		}
		err = storage.withLock(policy, mutate)
		if err != nil {
			return err
		}
		manager.forget()
		return nil
	}
	return manager
}

// FileSettingsManager creates a manager for the global settings file.
func FileSettingsManager(reg *Registry, orchDir types.OrchDir) *Manager {
	return SettingsManagerOver(reg, fileSettingsStorage(orchDir))
}

// InMemorySettingsManager creates a manager that reads and writes settings without touching a file.
func InMemorySettingsManager(reg *Registry, text orchd.Optional[string], file types.SettingsFilePath) *Manager {
	return SettingsManagerOver(reg, InMemorySettingsStorage(text, file))
}

// ProjectSettingsManager creates a manager for one project's settings file over its global file's.
func ProjectSettingsManager(reg *Registry, directory string, global types.SettingsManager, storageOf ...func(file types.SettingsFilePath) SettingsStorage) (*Manager, error) {
	resolved, err := projectFilePath(directory, global)
	if err != nil {
		return nil, err
	}
	if !resolved.Set {
		return nil, fmt.Errorf("%s is the directory that holds %s, so it has no project file. Write the global file.", directory, global.File())
	}
	makeStorage := projectSettingsStorage
	if len(storageOf) > 0 && storageOf[0] != nil {
		makeStorage = storageOf[0]
	}
	storage := makeStorage(types.SettingsFilePath(resolved.Value))
	manager := &Manager{file: storage.file(), scope: types.ProjectSettingsScope{Directory: directory, Global: global}, storage: storage, registry: reg}
	manager.read = storage.read
	manager.reloadFirst = reloaderOf(global)
	manager.load = mergedLoaderOf(reg, directory, global, func(string) (orchd.Optional[string], error) { return storage.read() })
	manager.update = func(ctx context.Context, mutate func(orchd.Optional[string]) (string, error)) error {
		current, err := global.Current()
		if err != nil {
			return err
		}
		lock := current.Lock
		policy := settingsLockPolicy{Retries: int(lock.Retries), IntervalMs: lock.IntervalMS, StaleMs: lock.StaleMS}
		return storage.withLock(policy, mutate)
	}
	return manager, nil
}

// ProjectViewSettingsManager creates the settings of a process that acts for one project, the CLI or an
// agent's own process: a read gives the merged settings of directory, read once and held until Reload or
// a write; a write goes to the global file.
func ProjectViewSettingsManager(reg *Registry, directory string, global types.SettingsManager) *Manager {
	manager := &Manager{file: global.File(), scope: types.ViewSettingsScope{Directory: directory, Global: global}, registry: reg, holds: true}
	manager.read = global.Text
	manager.reloadFirst = reloaderOf(global)
	manager.update = func(ctx context.Context, mutate func(orchd.Optional[string]) (string, error)) error {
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
func mergedLoaderOf(reg *Registry, directory string, global types.SettingsManager, read func(string) (orchd.Optional[string], error)) func() (*types.OrchSettings, error) {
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

// WithGlobalManager runs use with the global file's own manager behind manager, and returns what use returns.
// A manager that is the global file itself runs use with itself.
func WithGlobalManager[T any](manager types.SettingsManager, use func(global types.SettingsManager) (T, error)) (T, error) {
	global := manager
	switch scope := manager.Scope().(type) {
	case types.GlobalSettingsScope, *types.GlobalSettingsScope:
	case types.ProjectSettingsScope:
		global = scope.Global
	case *types.ProjectSettingsScope:
		global = scope.Global
	case types.ViewSettingsScope:
		global = scope.Global
	case *types.ViewSettingsScope:
		global = scope.Global
	}
	return use(global)
}

// forget drops the held snapshot, so the next read loads it again.
func (m *Manager) forget() {
	m.mu.Lock()
	m.held = nil
	m.mu.Unlock()
}

// loadLocked loads, converts and remembers one snapshot as the last good one; the caller holds the lock.
func (m *Manager) loadLocked() (snapshot, error) {
	settings, err := m.load()
	if err != nil {
		return snapshot{}, err
	}
	loaded := m.snapshotOf(settings)
	m.good = &loaded
	if m.holds && (settings != nil || m.holdsAbsence) {
		m.held = &loaded
	}
	return loaded, nil
}

// snapshot gives the held snapshot, or loads one.
func (m *Manager) snapshot() (snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.held != nil {
		return *m.held, nil
	}
	return m.loadLocked()
}

func (m *Manager) File() types.SettingsFilePath { return m.file }
func (m *Manager) Scope() types.SettingsScope   { return m.scope }

func (m *Manager) CurrentOrNull() (*types.OrchSettings, error) {
	loaded, err := m.snapshot()
	if err != nil {
		return nil, err
	}
	return cloneSettings(loaded.settings), nil
}

func (m *Manager) Current() (types.OrchSettings, error) {
	settings, err := m.CurrentOrNull()
	if err != nil {
		return types.OrchSettings{}, err
	}
	if settings == nil {
		return types.OrchSettings{}, errors.New(absentSettingsMessage(string(m.file)))
	}
	return *settings, nil
}

// Effective cannot fail: the tuned settings of the current snapshot, else of the last good one, else the defaults.
func (m *Manager) Effective() types.TunedSettings {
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
func (m *Manager) Timeouts() (types.OrchSettingsTimeouts, error) {
	current, err := m.CurrentOrNull()
	if err != nil {
		return types.OrchSettingsTimeouts{}, err
	}
	if current == nil {
		return m.registry.timeouts, nil
	}
	return current.Timeouts, nil
}

func (m *Manager) Text() (orchd.Optional[string], error) {
	return m.read()
}

func (m *Manager) Reload() (*types.OrchSettings, error) {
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

func (m *Manager) Update(ctx context.Context, mutate func(current orchd.Optional[string]) (string, error)) error {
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

// globalView is a process's settings manager as orchd reads it: the global keys of what the
// manager holds.
type globalView struct {
	manager types.SettingsManager
}

func (m globalView) File() types.SettingsFilePath { return m.manager.File() }

func (m globalView) Scope() types.SettingsScope { return m.manager.Scope() }

func (m globalView) Effective() types.TunedSettings { return m.manager.Effective() }

func (m globalView) Update(ctx context.Context, mutate func(current orchd.Optional[string]) (string, error)) error {
	return m.manager.Update(ctx, mutate)
}

func (m globalView) Current() (types.GlobalSettings, error) {
	value, err := m.manager.Current()
	if err != nil {
		return types.GlobalSettings{}, err
	}
	return GlobalSettingsOf(value), nil
}

func (m globalView) CurrentOrNull() (*types.GlobalSettings, error) {
	value, err := m.manager.CurrentOrNull()
	if err != nil || value == nil {
		return nil, err
	}
	global := GlobalSettingsOf(*value)
	return &global, nil
}

func (m globalView) Reload() (*types.GlobalSettings, error) {
	value, err := m.manager.Reload()
	if err != nil || value == nil {
		return nil, err
	}
	global := GlobalSettingsOf(*value)
	return &global, nil
}

// GlobalSettingsView is a process's settings manager as orchd reads it: the global keys alone.
func GlobalSettingsView(manager types.SettingsManager) globalView {
	return globalView{manager}
}
