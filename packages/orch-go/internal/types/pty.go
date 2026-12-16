// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/pty.ts.
package types

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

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
	ExitCode int64                 `json:"exitCode"`
	Signal   orchd.Optional[int64] `json:"signal"`
}

// PtyProcess is one running pseudo-terminal and the program inside it: each field is one of its operations.
type PtyProcess struct {
	Pid    func() int64
	Write  func(data string) error
	Resize func(cols, rows int64) error
	Kill   func() error
	OnData func(listener func(data string))
	OnExit func(listener func(exit PtyExit))
}

// ptyOperations is what a running pseudo-terminal does.
type ptyOperations interface {
	Pid() int64
	Write(data string) error
	Resize(cols, rows int64) error
	Kill() error
	OnData(listener func(data string))
	OnExit(listener func(exit PtyExit))
}

// LendPtyProcess lends a pseudo-terminal's operations as a PtyProcess.
func LendPtyProcess(process ptyOperations) *PtyProcess {
	return &PtyProcess{Pid: process.Pid, Write: process.Write, Resize: process.Resize, Kill: process.Kill, OnData: process.OnData, OnExit: process.OnExit}
}

// PtyProvider is the PTY port. A nil process comes with an error.
type PtyProvider interface {
	Spawn(ctx context.Context, request PtySpawnRequest) (*PtyProcess, error)
}

// HeldStartRequest is what the holder needs to start one agent's PTY.
type HeldStartRequest struct {
	File string             `json:"file"`
	Args []string           `json:"args"`
	Cwd  string             `json:"cwd"`
	Env  map[string]*string `json:"env"`
}

// HeldPtySettings are the PTY sizes and scrollback the holder reads from settings.
type HeldPtySettings = OrchSettingsPty

// HeldTerminal is what one PTY this orchd holds is for.
type HeldTerminal interface {
	Kind() heldTerminalKind
	// HeldId is the id the terminal's PTY was started under.
	HeldId() string
}

// heldTerminalKind identifies a held terminal shape.
type heldTerminalKind string

const (
	heldTerminalKindAgent heldTerminalKind = "agent"
	heldTerminalKindLogin heldTerminalKind = "login"
)

type AgentHeldTerminal struct {
	Agent HereAgent `json:"agent"`
}

func (AgentHeldTerminal) Kind() heldTerminalKind { return heldTerminalKindAgent }

func (terminal AgentHeldTerminal) HeldId() string { return string(terminal.Agent.ID) }

type LoginHeldTerminal struct {
	ID HeldId `json:"id"`
}

func (LoginHeldTerminal) Kind() heldTerminalKind { return heldTerminalKindLogin }

func (terminal LoginHeldTerminal) HeldId() string { return string(terminal.ID) }

// HeldPtysByPid is the PTYs this orchd holds, as a backend role reaches them.
type HeldPtysByPid interface {
	// WriteToPid types into the PTY whose program has pid. False when no PTY held here runs it, or its write failed.
	WriteToPid(pid int64, data string) bool
	// RelaunchPid ends the program with pid and starts args under the same id. Nil when no PTY
	// held here runs pid.
	RelaunchPid(ctx context.Context, pid int64, args []string, env map[string]*string) (*int64, error)
}

// PtyScreenSize is the size of a screen orchd draws itself.
type PtyScreenSize struct {
	Cols int64 `json:"cols"`
	Rows int64 `json:"rows"`
}
