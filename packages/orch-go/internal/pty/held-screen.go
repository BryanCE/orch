package pty

import (
	"strings"
	"sync"

	"tuios.dev/vt"
	"tuios.dev/vt/snapshot"
)

// noScrollback is how a snapshot capture is told to carry no scrollback row: zero asks for its default.
const noScrollback = -1

// HeldScreen is a held PTY's screen on the tuios terminal emulator: the one place that knows
// the emulator. The TypeScript side draws on @xterm/headless and serializes with its addon.
type HeldScreen struct {
	mu       sync.Mutex
	terminal vt.Terminal
}

// HeldScreens opens the screen of one held PTY.
func HeldScreens(cols, rows, scrollback int64) *HeldScreen {
	return &HeldScreen{terminal: vt.NewWithScrollback(int(cols), int(rows), int(scrollback))}
}

func (s *HeldScreen) Write(data string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.terminal.Write([]byte(data))
	// The emulator queues its answers to a program's queries. A held screen answers nothing,
	// as the TypeScript side does: the answers are dropped.
	s.terminal.TakeResponses()
	return err
}

func (s *HeldScreen) Resize(cols, rows int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.terminal.Resize(int(cols), int(rows))
}

func (s *HeldScreen) Cols() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return int64(s.terminal.Width())
}

func (s *HeldScreen) Rows() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return int64(s.terminal.Height())
}

func (s *HeldScreen) LastLines(lines int64) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if lines <= 0 {
		return ""
	}
	shown := strings.Split(s.terminal.String(), "\n")
	if int64(len(shown)) >= lines {
		return strings.Join(shown[int64(len(shown))-lines:], "\n")
	}
	// The alternate screen has no scrollback above it.
	if s.terminal.IsAltScreen() {
		return strings.Join(shown, "\n")
	}
	history := int64(s.terminal.ScrollbackLen())
	first := max(history-(lines-int64(len(shown))), 0)
	above := make([]string, 0, history-first)
	for index := first; index < history; index++ {
		above = append(above, s.terminal.ScrollbackLine(int(index)).String())
	}
	return strings.Join(append(above, shown...), "\n")
}

func (s *HeldScreen) Serialize(scrollback int64) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	carried := int(scrollback)
	if carried <= 0 {
		carried = noScrollback
	}
	state := snapshot.Capture(s.terminal, s.terminal.Width(), s.terminal.Height(), carried, 0)
	return string(snapshot.Replay(state))
}

func (s *HeldScreen) Dispose() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.terminal.Close()
}
