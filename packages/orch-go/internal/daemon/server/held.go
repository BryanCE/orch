package server

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// resetScreen is the bytes that reset a terminal to an empty screen: a viewer's screen after a
// relaunch, matching the new program's fresh one.
const resetScreen = "\x1bc"

type heldSubscriber struct {
	onData func(data string)
	onExit func(exit types.PtyExit)
}

// heldEntry is one held screen and what feeds it: a PTY, or a writer in orchd when pty is nil.
type heldEntry struct {
	pty         types.PtyProcess
	request     types.HeldStartRequest
	close       func()
	screen      types.HeldScreen
	subscribers map[*heldSubscriber]struct{}
}

// PtyHold is the screens fed by held PTYs or orchd writers, with one replay and live output path.
type PtyHold struct {
	provider types.PtyProvider
	screens  types.HeldScreens
	settings func() types.HeldPtySettings
	ended    func(key string, exit types.PtyExit, screen string)
	exited   func()

	mu      sync.Mutex
	entries map[string]*heldEntry
	// starting is the ids whose PTY is being started, so a second start for one is refused at once.
	starting map[string]struct{}
	// relaunching is the ids whose program a relaunch is ending, so that exit is not a death the
	// liveness pass acts on: the relaunch records the new program's pid itself.
	relaunching map[string]struct{}
}

// NewPtyHold makes an empty hold. ended hears each PTY program's exit with the screen it left,
// so a program that dies at launch leaves its reason somewhere; nil hears nothing. exited hears
// the same exit once the hold has let it go, so the liveness pass can write the agent exited at
// once; nil hears nothing.
func NewPtyHold(provider types.PtyProvider, screens types.HeldScreens, settings func() types.HeldPtySettings, ended func(key string, exit types.PtyExit, screen string), exited func()) *PtyHold {
	if ended == nil {
		ended = func(string, types.PtyExit, string) {}
	}
	if exited == nil {
		exited = func() {}
	}
	return &PtyHold{provider: provider, screens: screens, settings: settings, ended: ended, exited: exited, entries: map[string]*heldEntry{}, starting: map[string]struct{}{}, relaunching: map[string]struct{}{}}
}

func alreadyHeld(key string) error { return fmt.Errorf("a PTY is already held for %s", key) }

// Start runs the request's program in a new PTY held under key and returns its pid.
func (h *PtyHold) Start(ctx context.Context, key string, request types.HeldStartRequest) (int64, error) {
	h.mu.Lock()
	_, held := h.entries[key]
	_, starting := h.starting[key]
	if held || starting {
		h.mu.Unlock()
		return 0, alreadyHeld(key)
	}
	settings := h.settings()
	h.starting[key] = struct{}{}
	h.mu.Unlock()
	pty, err := h.provider.Spawn(ctx, types.PtySpawnRequest{File: request.File, Args: request.Args, Cwd: request.Cwd, Env: request.Env, Term: settings.Term, Cols: settings.Cols, Rows: settings.Rows})
	h.mu.Lock()
	delete(h.starting, key)
	if err != nil {
		h.mu.Unlock()
		return 0, err
	}
	entry := h.openEntry(key, &heldEntry{pty: pty, request: request}, settings.Cols, settings.Rows, settings.ScrollbackLines)
	h.mu.Unlock()
	pty.OnData(func(data string) { h.output(entry, data) })
	pty.OnExit(func(exit types.PtyExit) { h.end(key, entry, exit) })
	return pty.Pid(), nil
}

// heldWriter is a screen whose transcript orchd writes.
type heldWriter struct {
	hold  *PtyHold
	entry *heldEntry
	mu    sync.Mutex
	done  bool
}

func (w *heldWriter) Write(text string) {
	w.mu.Lock()
	done := w.done
	w.mu.Unlock()
	if !done {
		w.hold.output(w.entry, text)
	}
}

func (w *heldWriter) Close() { w.entry.close() }

// OpenScreen opens a screen whose transcript orchd writes instead of a PTY.
func (h *PtyHold) OpenScreen(key string, size types.PtyScreenSize) (types.PtyScreen, error) {
	h.mu.Lock()
	_, held := h.entries[key]
	_, starting := h.starting[key]
	if held || starting {
		h.mu.Unlock()
		return nil, alreadyHeld(key)
	}
	writer := &heldWriter{hold: h}
	entry := &heldEntry{}
	entry.close = func() {
		writer.mu.Lock()
		done := writer.done
		writer.done = true
		writer.mu.Unlock()
		if !done {
			h.end(key, entry, types.PtyExit{})
		}
	}
	writer.entry = h.openEntry(key, entry, size.Cols, size.Rows, h.settings().ScrollbackLines)
	h.mu.Unlock()
	return writer, nil
}

// openEntry gives an entry its screen and holds it under key. The caller holds h.mu.
func (h *PtyHold) openEntry(key string, entry *heldEntry, cols, rows, scrollback int64) *heldEntry {
	entry.screen = h.screens(cols, rows, scrollback)
	entry.subscribers = map[*heldSubscriber]struct{}{}
	h.entries[key] = entry
	return entry
}

func (h *PtyHold) subscribersOf(entry *heldEntry) []*heldSubscriber {
	list := make([]*heldSubscriber, 0, len(entry.subscribers))
	for subscriber := range entry.subscribers {
		list = append(list, subscriber)
	}
	return list
}

// output draws data on the entry's screen, then hands it to the entry's subscribers.
func (h *PtyHold) output(entry *heldEntry, data string) {
	h.mu.Lock()
	entry.screen.Write(data)
	subscribers := h.subscribersOf(entry)
	h.mu.Unlock()
	for _, subscriber := range subscribers {
		subscriber.onData(data)
	}
}

// end lets an entry go: it reports a PTY's exit with the screen it left, and ends its subscribers.
func (h *PtyHold) end(key string, entry *heldEntry, exit types.PtyExit) {
	h.mu.Lock()
	left := ""
	if entry.pty != nil {
		left = strings.TrimSpace(entry.screen.LastLines(entry.screen.Rows()))
	}
	if h.entries[key] == entry {
		delete(h.entries, key)
	}
	subscribers := h.subscribersOf(entry)
	entry.subscribers = map[*heldSubscriber]struct{}{}
	entry.screen.Dispose()
	_, relaunching := h.relaunching[key]
	h.mu.Unlock()
	if entry.pty != nil {
		h.ended(key, exit, left)
	}
	for _, subscriber := range subscribers {
		subscriber.onExit(exit)
	}
	if entry.pty != nil && !relaunching {
		h.exited()
	}
}

// entry is the entry held under key. The caller holds h.mu.
func (h *PtyHold) entry(key string) (*heldEntry, error) {
	entry, held := h.entries[key]
	if !held {
		return nil, fmt.Errorf("no PTY is held for %s", key)
	}
	return entry, nil
}

func (h *PtyHold) Has(terminal types.HeldTerminal) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, held := h.entries[types.HeldId(terminal)]
	return held
}

func (h *PtyHold) readScreen(terminal types.HeldTerminal, read func(*heldEntry) string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	entry, err := h.entry(types.HeldId(terminal))
	if err != nil {
		return "", err
	}
	return read(entry), nil
}

func (h *PtyHold) Snapshot(terminal types.HeldTerminal) (string, error) {
	return h.readScreen(terminal, func(entry *heldEntry) string {
		return entry.screen.Serialize(h.settings().ScrollbackLines)
	})
}

func (h *PtyHold) Text(terminal types.HeldTerminal, lines int64) (string, error) {
	return h.readScreen(terminal, func(entry *heldEntry) string { return entry.screen.LastLines(lines) })
}

// Subscribe hears a terminal's output and its end. The function it returns stops the hearing.
func (h *PtyHold) Subscribe(terminal types.HeldTerminal, onData func(data string), onExit func(exit types.PtyExit)) (func(), error) {
	key := types.HeldId(terminal)
	subscriber := &heldSubscriber{onData: onData, onExit: onExit}
	h.mu.Lock()
	defer h.mu.Unlock()
	entry, err := h.entry(key)
	if err != nil {
		return nil, err
	}
	entry.subscribers[subscriber] = struct{}{}
	// A relaunch moves its subscribers to the new entry, so the one it is in now lets it go.
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if current, held := h.entries[key]; held {
			delete(current.subscribers, subscriber)
		}
	}, nil
}

func (h *PtyHold) Write(terminal types.HeldTerminal, data string) error {
	h.mu.Lock()
	entry, err := h.entry(types.HeldId(terminal))
	h.mu.Unlock()
	if err != nil {
		return err
	}
	if entry.pty != nil {
		entry.pty.Write(data)
	}
	return nil
}

func (h *PtyHold) Resize(terminal types.HeldTerminal, cols, rows int64) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	entry, err := h.entry(types.HeldId(terminal))
	if err != nil {
		return err
	}
	if entry.pty != nil {
		entry.pty.Resize(cols, rows)
	}
	entry.screen.Resize(cols, rows)
	return nil
}

// byPid is the PTY entry whose program has pid, and its key. The caller holds h.mu.
func (h *PtyHold) byPid(pid int64) (string, *heldEntry) {
	for key, entry := range h.entries {
		if entry.pty != nil && entry.pty.Pid() == pid {
			return key, entry
		}
	}
	return "", nil
}

// WriteToPid types into the PTY whose program has pid: a backend role addresses a held agent by
// the handle it recorded, which is that pid. False when no PTY held here runs it.
func (h *PtyHold) WriteToPid(pid int64, data string) bool {
	h.mu.Lock()
	_, entry := h.byPid(pid)
	h.mu.Unlock()
	if entry == nil {
		return false
	}
	entry.pty.Write(data)
	return true
}

// RelaunchPid ends the program with pid, then starts args under the same id once its exit has
// arrived: the id is held once, and its entry goes only with that exit. The subscribers follow
// the agent, not the program: they never see this exit, their screen is reset to the new empty
// one at the size it had, and they take the new program's output from there. A relaunch that
// cannot start ends them with the old program's exit.
func (h *PtyHold) RelaunchPid(ctx context.Context, pid int64, args []string, env map[string]*string) (*int64, error) {
	h.mu.Lock()
	key, entry := h.byPid(pid)
	if entry == nil {
		h.mu.Unlock()
		return nil, nil
	}
	subscribers := h.subscribersOf(entry)
	cols, rows := entry.screen.Cols(), entry.screen.Rows()
	exited := make(chan types.PtyExit, 1)
	entry.subscribers = map[*heldSubscriber]struct{}{{onData: func(string) {}, onExit: func(exit types.PtyExit) { exited <- exit }}: {}}
	h.relaunching[key] = struct{}{}
	h.mu.Unlock()
	defer h.endRelaunch(key)
	entry.pty.Kill()
	exit := <-exited
	request := entry.request
	request.Args, request.Env = append([]string(nil), args...), env
	started, err := h.Start(ctx, key, request)
	if err != nil {
		for _, subscriber := range subscribers {
			subscriber.onExit(exit)
		}
		return nil, err
	}
	h.mu.Lock()
	next, err := h.entry(key)
	if err != nil {
		h.mu.Unlock()
		return nil, err
	}
	if next.pty != nil {
		next.pty.Resize(cols, rows)
	}
	next.screen.Resize(cols, rows)
	for _, subscriber := range subscribers {
		next.subscribers[subscriber] = struct{}{}
	}
	h.mu.Unlock()
	for _, subscriber := range subscribers {
		subscriber.onData(resetScreen)
	}
	return &started, nil
}

// endRelaunch lets go of key's relaunch, so the program that runs under it next is a death again.
func (h *PtyHold) endRelaunch(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.relaunching, key)
}

func (h *PtyHold) Kill(key string) error {
	h.mu.Lock()
	entry, err := h.entry(key)
	h.mu.Unlock()
	if err != nil {
		return err
	}
	if entry.pty != nil {
		entry.pty.Kill()
	} else {
		entry.close()
	}
	return nil
}

func (h *PtyHold) Count() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return int64(len(h.entries))
}

func (h *PtyHold) Ids() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	ids := make([]string, 0, len(h.entries))
	for key := range h.entries {
		ids = append(ids, key)
	}
	return ids
}

func (h *PtyHold) KillAll() {
	for _, key := range h.Ids() {
		_ = h.Kill(key)
	}
}
