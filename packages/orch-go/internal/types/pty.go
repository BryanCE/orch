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
	WriteToPid(pid int64, data string) bool
	RelaunchPid(ctx context.Context, pid int64, args []string, env map[string]*string) (*int64, error)
}

// PtyScreens are screens orchd draws itself.
type PtyScreens interface {
	OpenScreen(key string, size PtyScreenSize) PtyScreen
}
type PtyScreenSize struct {
	Cols int64 `json:"cols"`
	Rows int64 `json:"rows"`
}
type PtyScreen interface {
	Write(text string)
	Close()
}

// PtyHolder is every PTY this orchd holds, by the id it was started under.
type PtyHolder interface {
	Start(ctx context.Context, id string, request HeldStartRequest) (*int64, error)
	Has(terminal HeldTerminal) bool
	Snapshot(terminal HeldTerminal) string
	Text(terminal HeldTerminal, lines int64) string
	Subscribe(terminal HeldTerminal, onData func(data string), onExit func(exit PtyExit)) func()
	Write(terminal HeldTerminal, data string)
	Resize(terminal HeldTerminal, cols, rows int64)
	Kill(id string)
	Count() int64
	Ids() []string
	KillAll()
}
