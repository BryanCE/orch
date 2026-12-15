package pty

import (
	"strings"
	"sync"

	"tuios.dev/vt"
	"tuios.dev/vt/snapshot"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// noScrollback is how a snapshot capture is told to carry no scrollback row: zero asks for its default.
const noScrollback = -1

// heldScreen is a held PTY's screen on the tuios terminal emulator: the one place that knows
// the emulator. The TypeScript side draws on @xterm/headless and serializes with its addon.
type heldScreen struct {
	mu       sync.Mutex
	terminal vt.Terminal
}

// HeldScreens opens the screen of one held PTY.
func HeldScreens(cols, rows, scrollback int64) types.HeldScreen {
	return &heldScreen{terminal: vt.NewWithScrollback(int(cols), int(rows), int(scrollback))}
}

func (s *heldScreen) Write(data string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.terminal.Write([]byte(data))
	// The emulator queues its answers to a program's queries. A held screen answers nothing,
	// as the TypeScript side does: the answers are dropped.
	s.terminal.TakeResponses()
	return err
}

func (s *heldScreen) Resize(cols, rows int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.terminal.Resize(int(cols), int(rows))
}

func (s *heldScreen) Cols() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return int64(s.terminal.Width())
}

func (s *heldScreen) Rows() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return int64(s.terminal.Height())
}

func (s *heldScreen) LastLines(lines int64) string {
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

func (s *heldScreen) Serialize(scrollback int64) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	carried := int(scrollback)
	if carried <= 0 {
		carried = noScrollback
	}
	state := snapshot.Capture(s.terminal, s.terminal.Width(), s.terminal.Height(), carried, 0)
	return string(snapshot.Replay(state))
}

func (s *heldScreen) Dispose() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.terminal.Close()
}
