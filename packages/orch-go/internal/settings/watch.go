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
	// load reads the file now. An error keeps the last value and warns once per distinct failure.
	load     func() (T, error)
	onChange func(T)
	onWarn   func(string)
	// floor is the highest directory the watch may stand in. While a directory between it and the
	// file is missing, the watch stands in the deepest one that exists and moves down as each appears.
	floor string
	// onGone hears that the floor itself is gone: the watch has stopped.
	onGone func()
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
// is missing, in the deepest existing directory at or below floor, and moves as directories appear and
// go. One save raises several directory events. Each reloads at once; an event for a file whose
// signature the last load already read is skipped, so a save publishes once. An invalid file keeps the
// last-good value and warns once per distinct failure. The first load is the caller's.
func watchFile[T any](file string, opts fileWatchOptions[T]) (*settingsWatch, error) {
	if opts.load == nil {
		return nil, errors.New("a file watch requires a load function")
	}
	target, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	floor, err := filepath.Abs(opts.floor)
	if err != nil {
		return nil, err
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	w := &fileWatch[T]{opts: opts, watcher: watcher, target: target, floor: floor, loadedStat: statSignature(target)}
	handle := &settingsWatch{stop: w.stop, reload: func() { w.reload(true) }}
	if !w.arm() {
		return handle, nil
	}
	go w.run()
	return handle, nil
}

// fileWatch is one running watch of a file, standing in a directory on the way to it.
type fileWatch[T any] struct {
	opts    fileWatchOptions[T]
	watcher *fsnotify.Watcher
	target  string
	floor   string

	mu         sync.Mutex
	stopped    bool
	standing   string
	loadedStat string
	badState   string
}

// warn passes a message to the caller's warning hook, when it has one.
func (w *fileWatch[T]) warn(message string) {
	if w.opts.onWarn != nil {
		w.opts.onWarn(message)
	}
}

// reload loads the file when its signature changed since the last clean load, or always when forced.
// Keeping the last-good value is the absence of a call, not a cached copy: a failed load never
// reaches onChange, so the caller still holds the last value that loaded cleanly.
func (w *fileWatch[T]) reload(force bool) {
	w.mu.Lock()
	if w.stopped {
		w.mu.Unlock()
		return
	}
	if !force && statSignature(w.target) == w.loadedStat {
		w.mu.Unlock()
		return
	}
	currentStat, loaded, loadErr := w.stableLoad()
	if loadErr == nil {
		w.loadedStat = currentStat
		w.badState = ""
		w.mu.Unlock()
		w.opts.onChange(loaded)
		return
	}
	state := fmt.Sprintf("%s:%s", currentStat, loadErr.Error())
	repeat := state == w.badState
	w.badState = state
	w.mu.Unlock()
	if !repeat {
		w.warn(loadErr.Error())
	}
}

// stableLoadAttempts bounds the loads of a file that writes keep replacing.
const stableLoadAttempts = 3

// stableLoad loads the file and the signature of what it loaded: a write that lands between the signature
// and the load makes the load run again, so one broken write warns once.
func (w *fileWatch[T]) stableLoad() (string, T, error) {
	before := statSignature(w.target)
	loaded, err := w.opts.load()
	for attempt := 1; attempt < stableLoadAttempts; attempt++ {
		after := statSignature(w.target)
		if after == before {
			break
		}
		before = after
		loaded, err = w.opts.load()
	}
	return before, loaded, err
}

// stop ends the watch once.
func (w *fileWatch[T]) stop() {
	w.mu.Lock()
	if w.stopped {
		w.mu.Unlock()
		return
	}
	w.stopped = true
	w.mu.Unlock()
	if err := w.watcher.Close(); err != nil {
		w.warn(fmt.Sprintf("close settings watch: %v", err))
	}
}

// arm moves the watch to the deepest existing directory on the way to the file. It reports false
// when the floor is gone and the watch has stopped.
func (w *fileWatch[T]) arm() bool {
	w.mu.Lock()
	if w.stopped {
		w.mu.Unlock()
		return false
	}
	var removeErr error
	if w.standing != "" {
		removeErr = w.watcher.Remove(w.standing)
		w.standing = ""
	}
	deepest := deepestDirectory(filepath.Dir(w.target), w.floor)
	var addErr error
	if deepest.Set {
		addErr = w.watcher.Add(deepest.Value)
		if addErr == nil {
			w.standing = deepest.Value
		}
	}
	w.mu.Unlock()
	if removeErr != nil {
		w.warn(fmt.Sprintf("remove settings watch: %v", removeErr))
	}
	if !deepest.Set {
		w.floorGone()
		return false
	}
	if addErr != nil {
		w.warn(addErr.Error())
	}
	return true
}

// floorGone stops the watch and tells the caller the floor is gone.
func (w *fileWatch[T]) floorGone() {
	w.stop()
	if w.opts.onGone != nil {
		w.opts.onGone()
	}
}

// moved re-arms the watch and reloads when it still stands.
func (w *fileWatch[T]) moved() {
	if w.arm() {
		w.reload(false)
	}
}

// next is the name the watch waits for in the directory it stands in: the file's own name, or the
// next directory down on the way to it.
func (w *fileWatch[T]) next(directory string) (string, bool) {
	name := filepath.Base(w.target)
	if directory == filepath.Dir(w.target) {
		return name, true
	}
	rest, err := filepath.Rel(directory, w.target)
	if err != nil {
		return name, true
	}
	return strings.Split(rest, string(filepath.Separator))[0], false
}

// standingDirectory is the directory the watch stands in now.
func (w *fileWatch[T]) standingDirectory() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.standing
}

// run follows the watcher's events and errors until it closes.
func (w *fileWatch[T]) run() {
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.onEvent(event)
		case watchErr, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			if util.IsDirectory(w.standingDirectory()) {
				w.warn(watchErr.Error())
			}
			w.moved()
		}
	}
}

// onEvent reloads on an event for the file, and moves the watch when its directory went or the next
// directory down appeared.
func (w *fileWatch[T]) onEvent(event fsnotify.Event) {
	directory := w.standingDirectory()
	if directory == "" || !util.IsDirectory(directory) {
		w.moved()
		return
	}
	wanted, atFile := w.next(directory)
	base := filepath.Base(event.Name)
	if atFile {
		if namesFile(wanted, orchd.Some(base)) {
			w.reload(false)
		}
		return
	}
	if base == wanted && util.IsDirectory(filepath.Join(directory, wanted)) {
		w.moved()
	}
}

// watchSettings watches the global file from its directory, which it makes private. The first load is
// deliberately unguarded: settings that cannot be read at startup is fatal to the caller, not something
// to warn about and continue on.
func watchSettings[T any](file types.SettingsFilePath, opts types.SettingsWatchOptions[T]) (*settingsWatch, error) {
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
		load:     opts.Load,
		onChange: opts.OnChange,
		onWarn:   opts.OnWarn,
		floor:    directory,
		onGone: func() {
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

// statSignature is what a save changes: a tmp+rename write gives the file a new index, and an in-place
// write a new time or size. A file time on Windows can stay the same across two quick writes.
func statSignature(file string) string {
	info, err := os.Stat(file)
	if err != nil {
		return "missing"
	}
	index, err := util.FileIndex(file)
	if err != nil {
		return "missing"
	}
	return fmt.Sprintf("%d:%d:%d", info.ModTime().UnixNano(), info.Size(), index)
}
