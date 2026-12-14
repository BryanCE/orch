package settings

import (
	"errors"
	"path/filepath"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// heldProject is one project held: its settings as last loaded, and the watch that keeps them current.
type heldProject struct {
	value types.ProjectSettings
	watch types.SettingsWatch
}

type settingsHandler struct {
	install      types.SettingsManager
	onWarn       func(string)
	mu           sync.Mutex
	listeners    map[int]func(types.SettingsChange)
	nextListener int
	projects     map[string]*heldProject
	installWatch types.SettingsWatch
	stopped      bool
}

// CreateSettingsHandler is the settings handler over install: see types.SettingsHandler. onWarn hears a
// settings file that failed to load (the last good value stays) and a subscriber that failed.
func CreateSettingsHandler(install types.SettingsManager, onWarn func(string)) types.SettingsHandler {
	return &settingsHandler{
		install:   install,
		onWarn:    onWarn,
		listeners: map[int]func(types.SettingsChange){},
		projects:  map[string]*heldProject{},
	}
}

func (h *settingsHandler) emit(change types.SettingsChange) {
	h.mu.Lock()
	listeners := make([]func(types.SettingsChange), 0, len(h.listeners))
	for id := 0; id < h.nextListener; id++ {
		if listener, ok := h.listeners[id]; ok {
			listeners = append(listeners, listener)
		}
	}
	h.mu.Unlock()
	for _, listener := range listeners {
		h.notify(listener, change)
	}
}

func (h *settingsHandler) notify(listener func(types.SettingsChange), change types.SettingsChange) {
	defer func() {
		if failure := recover(); failure != nil {
			h.onWarn("a settings subscriber failed on a " + string(change.Kind) + " change: " + util.ErrorMessage(failure))
		}
	}()
	listener(change)
}

// dropProjects lets go of every project: the install settings moved, so every project's merge and file
// path may have. Each is held again, from the new install settings, the next time it is asked for.
func (h *settingsHandler) dropProjects() {
	h.mu.Lock()
	held := h.projects
	h.projects = map[string]*heldProject{}
	h.mu.Unlock()
	for _, project := range held {
		project.watch.Stop()
	}
}

func (h *settingsHandler) ForProject(directory *string) (types.ProjectSettings, error) {
	if directory == nil {
		return InstallOnlySettings(h.install)
	}
	key, err := filepath.Abs(*directory)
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
	file, err := ProjectFilePath(key, h.install)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	value, err := ProjectSettings(key, h.install, readProjectFile)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	// A project directory that is not there has nothing to follow: its value is served as read.
	if file == nil || stopped || !util.IsDirectory(key) {
		return value, nil
	}
	entry := &heldProject{value: value}
	watch, err := WatchFile(*file, FileWatchOptions[types.ProjectSettings]{
		// A file that will not parse, such as one caught mid-save, keeps the last good value.
		Load: func() (types.ProjectSettings, error) {
			next, err := ProjectSettings(key, h.install, readProjectFile)
			if err != nil {
				return types.ProjectSettings{}, err
			}
			if _, err := ValidProjectSettings(next); err != nil {
				return types.ProjectSettings{}, err
			}
			return next, nil
		},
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

func (h *settingsHandler) EditInstall() types.SettingsManager {
	return h.install
}

func (h *settingsHandler) EditProject(directory string) (types.SettingsManager, error) {
	file, err := ProjectFilePath(directory, h.install)
	if err != nil || file == nil {
		return nil, err
	}
	return ProjectSettingsManager(directory, h.install)
}

func (h *settingsHandler) Subscribe(listener func(types.SettingsChange)) func() {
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

func (h *settingsHandler) FollowInstall() error {
	h.mu.Lock()
	if h.installWatch != nil || h.stopped {
		h.mu.Unlock()
		return nil
	}
	h.mu.Unlock()
	started := false
	watch, err := WatchSettings(h.install.File(), types.SettingsWatchOptions[types.OrchSettings]{
		Load: func() (types.OrchSettings, error) {
			next, err := h.install.Reload()
			if err != nil {
				return types.OrchSettings{}, err
			}
			if next == nil {
				return types.OrchSettings{}, errors.New(AbsentSettingsMessage(string(h.install.File())))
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
			h.emit(types.SettingsChange{Kind: types.SettingsChangeInstall})
		},
		OnWarn: h.onWarn,
	})
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.installWatch = watch
	h.mu.Unlock()
	return nil
}

func (h *settingsHandler) Following() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.installWatch != nil
}

func (h *settingsHandler) Reload() error {
	h.mu.Lock()
	watch := h.installWatch
	h.mu.Unlock()
	if watch != nil {
		watch.Reload()
		return nil
	}
	if _, err := h.install.Reload(); err != nil {
		return err
	}
	h.dropProjects()
	h.emit(types.SettingsChange{Kind: types.SettingsChangeInstall})
	return nil
}

func (h *settingsHandler) Stop() {
	h.mu.Lock()
	h.stopped = true
	watch := h.installWatch
	h.installWatch = nil
	h.listeners = map[int]func(types.SettingsChange){}
	h.mu.Unlock()
	if watch != nil {
		watch.Stop()
	}
	h.dropProjects()
}
