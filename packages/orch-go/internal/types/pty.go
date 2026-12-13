// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/pty.ts.
package types

import "context"

// PtySpawnRequest is one program to run inside a pseudo-terminal.
type PtySpawnRequest struct {
	File string             `json:"file"`
	Args []string           `json:"args"`
	Cwd  string             `json:"cwd"`
	Env  map[string]*string `json:"env"`
	Term string             `json:"term"`
	Cols int64              `json:"cols"`
	Rows int64              `json:"rows"`
}

// PtyExit is how a PTY's program ended.
type PtyExit struct {
	ExitCode int64  `json:"exitCode"`
	Signal   *int64 `json:"signal"`
}

// PtyProcess is one running pseudo-terminal and the program inside it.
type PtyProcess interface {
	Pid() int64
	Write(data string)
	Resize(cols, rows int64)
	Kill()
	OnData(listener func(data string))
	OnExit(listener func(exit PtyExit))
}

// PtyProvider is the PTY port.
type PtyProvider interface {
	Spawn(ctx context.Context, request PtySpawnRequest) (PtyProcess, error)
}

// HeldStartRequest is what the holder needs to start one agent's PTY.
type HeldStartRequest struct {
	File string             `json:"file"`
	Args []string           `json:"args"`
	Cwd  string             `json:"cwd"`
	Env  map[string]*string `json:"env"`
}

// HeldPtySettings are the PTY sizes and scrollback the holder reads from settings.
type HeldPtySettings struct {
	ScrollbackLines int64  `json:"scrollback_lines"`
	Cols            int64  `json:"cols"`
	Rows            int64  `json:"rows"`
	Term            string `json:"term"`
}

// HeldTerminal is what one PTY this orchd holds is for.
type HeldTerminal interface{ Kind() HeldTerminalKind }

// HeldTerminalKind identifies a held terminal shape.
type HeldTerminalKind string

const (
	HeldTerminalKindAgent HeldTerminalKind = "agent"
	HeldTerminalKindLogin HeldTerminalKind = "login"
)

type AgentHeldTerminal struct {
	Agent HereAgent `json:"agent"`
}

func (AgentHeldTerminal) Kind() HeldTerminalKind { return HeldTerminalKindAgent }

type LoginHeldTerminal struct {
	ID string `json:"id"`
}

func (LoginHeldTerminal) Kind() HeldTerminalKind { return HeldTerminalKindLogin }

// HeldId returns the id a held terminal's PTY was started under.
func HeldId(terminal HeldTerminal) string {
	switch value := terminal.(type) {
	case AgentHeldTerminal:
		return string(value.Agent.ID)
	case LoginHeldTerminal:
		return value.ID
	default:
		panic("unknown held terminal")
	}
}

// HeldPtysByPid is the PTYs this orchd holds, as a backend role reaches them.
type HeldPtysByPid interface {
	// WriteToPid types into the PTY whose program has pid. False when no PTY held here runs it.
	WriteToPid(pid int64, data string) bool
	// RelaunchPid ends the program with pid and starts args under the same id. Nil when no PTY
	// held here runs pid.
	RelaunchPid(ctx context.Context, pid int64, args []string, env map[string]*string) (*int64, error)
}

// PtyScreens are screens orchd draws itself.
type PtyScreens interface {
	OpenScreen(key string, size PtyScreenSize) (PtyScreen, error)
}

// PtyScreenSize is the size of a screen orchd draws itself.
type PtyScreenSize struct {
	Cols int64 `json:"cols"`
	Rows int64 `json:"rows"`
}

// PtyScreen is a screen whose transcript orchd writes instead of a PTY.
type PtyScreen interface {
	Write(text string)
	Close()
}

// PtyHolder is every PTY this orchd holds, by the id it was started under. A method that names a
// terminal no PTY is held for fails.
type PtyHolder interface {
	Start(ctx context.Context, id string, request HeldStartRequest) (int64, error)
	Has(terminal HeldTerminal) bool
	Snapshot(terminal HeldTerminal) (string, error)
	Text(terminal HeldTerminal, lines int64) (string, error)
	Subscribe(terminal HeldTerminal, onData func(data string), onExit func(exit PtyExit)) (func(), error)
	Write(terminal HeldTerminal, data string) error
	Resize(terminal HeldTerminal, cols, rows int64) error
	Kill(id string) error
	Count() int64
	Ids() []string
	KillAll()
}

// HeldScreen is the terminal screen a held PTY's output is drawn on: what the TypeScript side
// keeps in a headless terminal emulator.
type HeldScreen interface {
	// Write draws output on the screen.
	Write(data string)
	Resize(cols, rows int64)
	Cols() int64
	Rows() int64
	// LastLines is the last lines rows of the screen and its scrollback as text, each row
	// without its trailing blanks, joined by newlines.
	LastLines(lines int64) string
	// Serialize is the bytes that redraw the screen and scrollback lines of its scrollback on
	// another terminal.
	Serialize(scrollback int64) string
	Dispose()
}

// HeldScreens opens the screen of one held PTY.
type HeldScreens func(cols, rows, scrollback int64) HeldScreen
