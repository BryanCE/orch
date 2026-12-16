package settings

import (
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// fileWatchOptions is what a file watch loads and hands on.
type fileWatchOptions[T any] struct {
	// Load reads the file now. An error keeps the last value and warns once per distinct failure.
	Load     func() (T, error)
	OnChange func(T)
	OnWarn   func(string)
	// Floor is the highest directory the watch may stand in. While a directory between it and the
	// file is missing, the watch stands in the deepest one that exists and moves down as each appears.
	Floor string
	// OnGone hears that the floor itself is gone: the watch has stopped.
	OnGone func()
}

type settingsWatch struct {
	stop   func()
	reload func()
}

func (w settingsWatch) Stop()   { w.stop() }
func (w settingsWatch) Reload() { w.reload() }

// watchFile is the one file watch every settings file goes through: the global file and each project
// file. Event driven only: a directory event is the one trigger, with no timer behind it.
//
// It watches a directory, not the file: a settings file is written tmp+rename, so a file watch follows
// the old inode and goes deaf after the first write. It stands in the file's directory, or, while that
// is missing, in the deepest existing directory at or below Floor, and moves as directories appear and
// go. One save raises several directory events. Each reloads at once; an event for a file whose
// signature the last load already read is skipped, so a save publishes once. An invalid file keeps the
// last-good value and warns once per distinct failure. The first load is the caller's.
func watchFile[T any](file string, opts fileWatchOptions[T]) (types.SettingsWatch, error) {
	if opts.Load == nil {
		return nil, errors.New("a file watch requires a load function")
	}
	target, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	floor, err := filepath.Abs(opts.Floor)
	if err != nil {
		return nil, err
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	name := filepath.Base(target)
	warn := func(message string) {
		if opts.OnWarn != nil {
			opts.OnWarn(message)
		}
	}

	var mu sync.Mutex
	stopped := false
	standing := ""
	loadedStat := statSignature(target)
	badState := ""

	// Keeping the last-good value is the absence of a call, not a cached copy: a failed load never
	// reaches OnChange, so the caller still holds the last value that loaded cleanly.
	reload := func(force bool) {
		mu.Lock()
		if stopped {
			mu.Unlock()
			return
		}
		currentStat := statSignature(target)
		if !force && currentStat == loadedStat {
			mu.Unlock()
			return
		}
		loaded, loadErr := opts.Load()
		if loadErr == nil {
			loadedStat = currentStat
			badState = ""
			mu.Unlock()
			opts.OnChange(loaded)
			return
		}
		state := fmt.Sprintf("%s:%s", currentStat, loadErr.Error())
		repeat := state == badState
		badState = state
		mu.Unlock()
		if !repeat {
			warn(loadErr.Error())
		}
	}
	stop := func() {
		mu.Lock()
		if stopped {
			mu.Unlock()
			return
		}
		stopped = true
		mu.Unlock()
		if err := watcher.Close(); err != nil {
			warn(fmt.Sprintf("close settings watch: %v", err))
		}
	}
	// arm moves the watch to the deepest existing directory on the way to the file. It reports false
	// when the floor is gone and the watch has stopped.
	arm := func() bool {
		mu.Lock()
		if stopped {
			mu.Unlock()
			return false
		}
		var removeErr error
		if standing != "" {
			removeErr = watcher.Remove(standing)
			standing = ""
		}
		deepest := deepestDirectory(filepath.Dir(target), floor)
		if !deepest.Set {
			mu.Unlock()
			if removeErr != nil {
				warn(fmt.Sprintf("remove settings watch: %v", removeErr))
			}
			stop()
			if opts.OnGone != nil {
				opts.OnGone()
			}
			return false
		}
		if err := watcher.Add(deepest.Value); err != nil {
			mu.Unlock()
			if removeErr != nil {
				warn(fmt.Sprintf("remove settings watch: %v", removeErr))
			}
			warn(err.Error())
			return true
		}
		standing = deepest.Value
		mu.Unlock()
		if removeErr != nil {
			warn(fmt.Sprintf("remove settings watch: %v", removeErr))
		}
		return true
	}
	moved := func() {
		if arm() {
			reload(false)
		}
	}
	// next is the name the watch waits for in the directory it stands in: the file's own name, or the
	// next directory down on the way to it.
	next := func(directory string) (string, bool) {
		if directory == filepath.Dir(target) {
			return name, true
		}
		rest, err := filepath.Rel(directory, target)
		if err != nil {
			return name, true
		}
		return strings.Split(rest, string(filepath.Separator))[0], false
	}

	if !arm() {
		return settingsWatch{stop: stop, reload: func() { reload(true) }}, nil
	}
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				mu.Lock()
				directory := standing
				mu.Unlock()
				if directory == "" || !util.IsDirectory(directory) {
					moved()
					continue
				}
				wanted, atFile := next(directory)
				base := filepath.Base(event.Name)
				if atFile {
					if namesFile(wanted, orchd.Some(base)) {
						reload(false)
					}
				} else if base == wanted && util.IsDirectory(filepath.Join(directory, wanted)) {
					moved()
				}
			case watchErr, ok := <-watcher.Errors:
				if !ok {
					return
				}
				mu.Lock()
				directory := standing
				mu.Unlock()
				if util.IsDirectory(directory) {
					warn(watchErr.Error())
				}
				moved()
			}
		}
	}()
	return settingsWatch{stop: stop, reload: func() { reload(true) }}, nil
}

// watchSettings watches the global file from its directory, which it makes private. The first load is
// deliberately unguarded: settings that cannot be read at startup is fatal to the caller, not something
// to warn about and continue on.
func watchSettings[T any](file types.SettingsFilePath, opts types.SettingsWatchOptions[T]) (types.SettingsWatch, error) {
	if opts.Load == nil {
		return nil, errors.New("settings watcher requires a load function")
	}
	directory := filepath.Dir(string(file))
	if err := util.EnsurePrivateDir(directory, 0o700); err != nil {
		return nil, err
	}
	initial, err := opts.Load()
	if err != nil {
		return nil, err
	}
	watch, err := watchFile(string(file), fileWatchOptions[T]{
		Load:     opts.Load,
		OnChange: opts.OnChange,
		OnWarn:   opts.OnWarn,
		Floor:    directory,
		OnGone: func() {
			if opts.OnWarn != nil {
				opts.OnWarn(directory + " is gone: settings changes are no longer followed")
			}
		},
	})
	if err != nil {
		return nil, err
	}
	opts.OnChange(initial)
	return watch, nil
}

// deepestDirectory is the deepest existing directory from start up to floor, or absent when even floor is
// gone or start is not under it.
func deepestDirectory(start string, floor string) orchd.Optional[string] {
	relative, err := filepath.Rel(floor, start)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		return orchd.Optional[string]{}
	}
	directory := start
	for {
		if util.IsDirectory(directory) {
			return orchd.Some(directory)
		}
		if directory == floor {
			return orchd.Optional[string]{}
		}
		directory = filepath.Dir(directory)
	}
}

// statSignature is what a save changes: a tmp+rename write gives the file a new modification time, and
// an in-place write a new time or size.
func statSignature(file string) string {
	info, err := os.Stat(file)
	if err != nil {
		return "missing"
	}
	return fmt.Sprintf("%d:%d", info.ModTime().UnixNano(), info.Size())
}
