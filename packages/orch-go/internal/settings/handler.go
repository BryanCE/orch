package settings

import (
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"path/filepath"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// heldProject is one project held: its settings as last loaded, and the watch that keeps them current.
type heldProject struct {
	value types.ProjectSettings
	watch *settingsWatch
}

// Handler serves the settings of the global file and of each project over it, and tells subscribers of a change.
type Handler struct {
	registry     *Registry
	global       types.SettingsManager
	onWarn       func(string)
	mu           sync.Mutex
	listeners    map[int]func(types.SettingsChange)
	nextListener int
	projects     map[string]*heldProject
	globalWatch  *settingsWatch
	stopped      bool
}

// CreateSettingsHandler is the settings handler over global: see types.SettingsHandler. onWarn hears a
// settings file that failed to load (the last good value stays) and a subscriber that failed.
func CreateSettingsHandler(reg *Registry, global types.SettingsManager, onWarn func(string)) *types.SettingsHandler {
	h := &Handler{
		registry:  reg,
		global:    global,
		onWarn:    onWarn,
		listeners: map[int]func(types.SettingsChange){},
		projects:  map[string]*heldProject{},
	}
	return &types.SettingsHandler{
		ForProject:   h.ForProject,
		EditGlobal:   h.EditGlobal,
		EditProject:  h.EditProject,
		Subscribe:    h.Subscribe,
		FollowGlobal: h.FollowGlobal,
		Following:    h.Following,
		Reload:       h.Reload,
		Stop:         h.Stop,
	}
}

func (h *Handler) emit(change types.SettingsChange) {
	h.mu.Lock()
	listeners := make([]func(types.SettingsChange), 0, len(h.listeners))
	for id := 0; id < h.nextListener; id++ {
		if listener, ok := h.listeners[id]; ok {
			listeners = append(listeners, listener)
		}
	}
	h.mu.Unlock()
	for _, listener := range listeners {
		listener(change)
	}
}

// dropProjects lets go of every project: the global settings moved, so every project's merge and file
// path may have. Each is held again, from the new global settings, the next time it is asked for.
func (h *Handler) dropProjects() {
	h.mu.Lock()
	held := h.projects
	h.projects = map[string]*heldProject{}
	h.mu.Unlock()
	for _, project := range held {
		project.watch.Stop()
	}
}

func (h *Handler) ForProject(directory orchd.Optional[string]) (types.ProjectSettings, error) {
	if !directory.Set {
		return GlobalOnlySettings(h.global)
	}
	key, err := filepath.Abs(directory.Value)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	h.mu.Lock()
	if held, ok := h.projects[key]; ok {
		value := held.value
		h.mu.Unlock()
		return value, nil
	}
	stopped := h.stopped
	h.mu.Unlock()
	file, err := projectFilePath(key, h.global)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	value, err := ProjectSettings(h.registry, key, h.global, ReadProjectFile)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	// A project directory that is not there has nothing to follow: its value is served as read.
	if !file.Set || stopped || !util.IsDirectory(key) {
		return value, nil
	}
	return h.followProject(key, file.Value, value)
}

// readValidProject reads a project's settings and refuses a value that does not validate.
func (h *Handler) readValidProject(key string) (types.ProjectSettings, error) {
	next, err := ProjectSettings(h.registry, key, h.global, ReadProjectFile)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	if _, err := ValidProjectSettings(next); err != nil {
		return types.ProjectSettings{}, err
	}
	return next, nil
}

// followProject watches a project's settings file and holds its value, keeping the first holder when
// another caller got there first.
func (h *Handler) followProject(key, file string, value types.ProjectSettings) (types.ProjectSettings, error) {
	entry := &heldProject{value: value}
	watch, err := watchFile(file, fileWatchOptions[types.ProjectSettings]{
		// A file that will not parse, such as one caught mid-save, keeps the last good value.
		Load: func() (types.ProjectSettings, error) { return h.readValidProject(key) },
		OnChange: func(next types.ProjectSettings) {
			h.mu.Lock()
			entry.value = next
			h.mu.Unlock()
			h.emit(types.SettingsChange{Kind: types.SettingsChangeProject, Directory: key})
		},
		OnWarn: h.onWarn,
		Floor:  key,
		OnGone: func() {
			h.mu.Lock()
			if h.projects[key] == entry {
				delete(h.projects, key)
			}
			h.mu.Unlock()
			h.emit(types.SettingsChange{Kind: types.SettingsChangeProject, Directory: key})
		},
	})
	if err != nil {
		return types.ProjectSettings{}, err
	}
	entry.watch = watch
	h.mu.Lock()
	if held, ok := h.projects[key]; ok {
		h.mu.Unlock()
		watch.Stop()
		return held.value, nil
	}
	h.projects[key] = entry
	h.mu.Unlock()
	return value, nil
}

func (h *Handler) EditGlobal() types.SettingsManager {
	return h.global
}

func (h *Handler) EditProject(directory string) (types.SettingsManager, error) {
	file, err := projectFilePath(directory, h.global)
	if err != nil || !file.Set {
		return nil, err
	}
	manager, err := ProjectSettingsManager(h.registry, directory, h.global)
	if err != nil {
		return nil, err
	}
	return manager, nil
}

func (h *Handler) Subscribe(listener func(types.SettingsChange)) func() {
	h.mu.Lock()
	id := h.nextListener
	h.nextListener++
	h.listeners[id] = listener
	h.mu.Unlock()
	return func() {
		h.mu.Lock()
		delete(h.listeners, id)
		h.mu.Unlock()
	}
}

func (h *Handler) FollowGlobal() error {
	h.mu.Lock()
	if h.globalWatch != nil || h.stopped {
		h.mu.Unlock()
		return nil
	}
	h.mu.Unlock()
	started := false
	watch, err := watchSettings(h.global.File(), types.SettingsWatchOptions[types.OrchSettings]{
		Load: func() (types.OrchSettings, error) {
			next, err := h.global.Reload()
			if err != nil {
				return types.OrchSettings{}, err
			}
			if next == nil {
				return types.OrchSettings{}, errors.New(AbsentSettingsMessage(string(h.global.File())))
			}
			return *next, nil
		},
		OnChange: func(types.OrchSettings) {
			// The first load is the start, not a change.
			if !started {
				started = true
				return
			}
			h.dropProjects()
			h.emit(types.SettingsChange{Kind: types.SettingsChangeGlobal})
		},
		OnWarn: h.onWarn,
	})
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.globalWatch = watch
	h.mu.Unlock()
	return nil
}

func (h *Handler) Following() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.globalWatch != nil
}

func (h *Handler) Reload() error {
	h.mu.Lock()
	watch := h.globalWatch
	h.mu.Unlock()
	if watch != nil {
		watch.Reload()
		return nil
	}
	if _, err := h.global.Reload(); err != nil {
		return err
	}
	h.dropProjects()
	h.emit(types.SettingsChange{Kind: types.SettingsChangeGlobal})
	return nil
}

func (h *Handler) Stop() {
	h.mu.Lock()
	h.stopped = true
	watch := h.globalWatch
	h.globalWatch = nil
	h.listeners = map[int]func(types.SettingsChange){}
	h.mu.Unlock()
	if watch != nil {
		watch.Stop()
	}
	h.dropProjects()
}
