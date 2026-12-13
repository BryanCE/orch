package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SettingsWatchOptions controls loading, notification, and debounce behavior for settings changes.
type SettingsWatchOptions[T any] struct {
	OnChange func(T)
	OnWarn   func(string)
	Debounce time.Duration
	Load     func() (T, error)
}

// SettingsWatch stops watching and can request a reload.
type SettingsWatch interface {
	Stop()
	Reload()
}

type settingsWatch struct {
	stop   func()
	reload func()
}

func (w settingsWatch) Stop()   { w.stop() }
func (w settingsWatch) Reload() { w.reload() }

// WatchSettings watches a file's change signal and publishes only settings that loaded cleanly.
func WatchSettings[T any](file types.SettingsFilePath, opts SettingsWatchOptions[T], changes <-chan struct{}) (SettingsWatch, error) {
	if opts.Load == nil {
		return nil, fmt.Errorf("settings watcher requires a load function")
	}
	if err := os.MkdirAll(filepath.Dir(string(file)), 0o700); err != nil {
		return nil, err
	}
	initial, err := opts.Load()
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	stopped := false
	var timer *time.Timer
	badState := ""
	finish := make(chan struct{})
	stop := func() {
		mu.Lock()
		if !stopped {
			stopped = true
			if timer != nil {
				timer.Stop()
			}
			close(finish)
		}
		mu.Unlock()
	}
	var schedule func()
	reload := func() {
		mu.Lock()
		if stopped {
			mu.Unlock()
			return
		}
		timer = nil
		mu.Unlock()
		loaded, loadErr := opts.Load()
		if loadErr == nil {
			mu.Lock()
			badState = ""
			mu.Unlock()
			opts.OnChange(loaded)
			return
		}
		state := fmt.Sprintf("%s:%s", statSignature(string(file)), loadErr.Error())
		mu.Lock()
		warn := state != badState
		badState = state
		mu.Unlock()
		if warn && opts.OnWarn != nil {
			opts.OnWarn(loadErr.Error())
		}
	}
	schedule = func() {
		mu.Lock()
		defer mu.Unlock()
		if stopped {
			return
		}
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(opts.Debounce, reload)
	}
	watch := settingsWatch{stop: stop, reload: schedule}
	go func() {
		defer stop()
		for {
			select {
			case <-finish:
				return
			case _, ok := <-changes:
				if !ok {
					return
				}
				schedule()
			}
		}
	}()
	opts.OnChange(initial)
	return watch, nil
}

func statSignature(file string) string {
	info, err := os.Stat(file)
	if err != nil {
		return "missing"
	}
	return fmt.Sprintf("%s:%d:%#v", info.ModTime().Format(time.RFC3339Nano), info.Size(), info.Sys())
}
