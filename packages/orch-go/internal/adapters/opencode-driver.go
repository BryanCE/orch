// How orchd runs opencode with its session held: every opencode agent is one session on the one
// server orchd shares between them (opencode-server.go). The `server` form shows the session on
// orchd's own screen; the `tui` form runs opencode's terminal program attached to the session.
package adapters

import (
	"context"
	"fmt"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// terminalArgv is the terminal program attached to sessionId on the server, started in the agent's directory.
func terminalArgv(server opencodeServer, sessionID types.SessionId, cwd string) []string {
	return []string{"opencode", "--server", server.URL(), "--session", string(sessionID), cwd}
}

// launchOf is what the launch asks of the session: its model and thinking level, and the variables
// its tools run with.
func launchOf(opts types.BackendSpawnOpts, env map[string]string) sessionLaunch {
	return sessionLaunch{Model: opts.Model, Thinking: opts.Thinking, Env: env}
}

// sessionOpenCwd is the directory a session opens in, whichever way it opens.
func sessionOpenCwd(open types.SessionOpen) (string, error) {
	switch request := open.(type) {
	case types.SessionOpenNew:
		return request.Cwd, nil
	case types.SessionOpenExisting:
		return request.Cwd, nil
	default:
		return "", fmt.Errorf("unknown session open kind %T", open)
	}
}

// opencodeDriver drives opencode through the servers its owner lends.
type opencodeDriver struct{ owner *opencodeServerOwner }

// OpencodeDriver drives opencode through the servers `owner` lends.
func OpencodeDriver(owner *opencodeServerOwner) opencodeDriver {
	return opencodeDriver{owner: owner}
}

var (
	serverDriverOnce sync.Once
	serverDriver     opencodeDriver
)

// opencodeServerDriver is orchd's one opencode server owner, and the driver every opencode agent runs on.
func opencodeServerDriver() opencodeDriver {
	serverDriverOnce.Do(func() { serverDriver = OpencodeDriver(newOpencodeServerOwner()) })
	return serverDriver
}

// SharesSessions is true: an opencode session lives in opencode's own store, which its terminal
// program reads too.
func (d opencodeDriver) SharesSessions() bool { return true }

// Reopens is true: a recorded session is a row in opencode's store; the server opens it by id.
func (d opencodeDriver) Reopens(context.Context, types.PipesProvider, types.OrchSettings) (bool, error) {
	return true, nil
}

// Probe asks the shared server who it is.
func (d opencodeDriver) Probe(ctx context.Context, openContext types.SessionOpenContext) (types.DriverIdentity, error) {
	return serverIdentity(ctx, d.owner, openContext)
}

// Connect borrows the shared server for one agent's session.
func (d opencodeDriver) Connect(ctx context.Context, opts types.BackendSpawnOpts, env map[string]string, openContext types.SessionOpenContext) (types.SessionConnection, error) {
	server, release, err := d.owner.Borrow(ctx, openContext)
	if err != nil {
		return types.SessionConnection{}, err
	}
	connection := opencodeConnection{server: server, release: release, launch: launchOf(opts, env), openContext: openContext}
	return types.SessionConnection{Process: connection.Process, Open: connection.Open}, nil
}

// Terminal attaches opencode's terminal program to a session on the shared server.
func (d opencodeDriver) Terminal() *types.TerminalAttachRole {
	return &types.TerminalAttachRole{ClientEnv: d.owner.ClientEnv, Attach: opencodeTerminal{owner: d.owner}.Attach}
}

// opencodeConnection is the shared server lent to one agent's session.
type opencodeConnection struct {
	server      opencodeServer
	release     func()
	launch      sessionLaunch
	openContext types.SessionOpenContext
}

// Process is the shared server's process. Its stderr is its owner's to log, not any one agent's.
func (c opencodeConnection) Process() types.SessionProcess {
	return types.SessionProcess{
		Pid:      int64(c.server.Pid()),
		Exited:   c.server.Exited(),
		Shared:   true,
		OnStderr: func(func(text string)) {},
		Release:  c.release,
	}
}

// Open opens the session on the shared server and drives it.
func (c opencodeConnection) Open(ctx context.Context, open types.SessionOpen, events types.SessionLinkEvents) (types.HeldSession, error) {
	sessionID, err := openSessionOn(ctx, c.server, open, c.launch, c.openContext)
	if err != nil {
		return types.HeldSession{}, err
	}
	cwd, err := sessionOpenCwd(open)
	if err != nil {
		return types.HeldSession{}, err
	}
	return driveSession(c.server, sessionID, cwd, c.launch, followNothing, events, c.openContext), nil
}

// opencodeTerminal attaches opencode's terminal program to the shared server.
type opencodeTerminal struct{ owner *opencodeServerOwner }

// attach opens the session and returns the terminal program that attaches to it. A session that
// fails to open gives the borrowed server back.
func (t opencodeTerminal) Attach(ctx context.Context, opts types.BackendSpawnOpts, env map[string]string, open types.SessionOpen, openContext types.SessionOpenContext) (*types.TerminalSession, error) {
	server, release, err := t.owner.Borrow(ctx, openContext)
	if err != nil {
		return nil, err
	}
	launch := launchOf(opts, env)
	sessionID, err := openSessionOn(ctx, server, open, launch, openContext)
	if err != nil {
		release()
		return nil, err
	}
	cwd, err := sessionOpenCwd(open)
	if err != nil {
		release()
		return nil, err
	}
	session := opencodeTerminalSession{server: server, release: release, sessionID: sessionID, cwd: cwd, launch: launch, openContext: openContext}
	return &types.TerminalSession{Argv: session.Argv(), Env: session.Env(), SessionId: session.sessionId(), Open: session.Open, Release: session.Release}, nil
}

// opencodeTerminalSession is one agent's session on the shared server, with a terminal program to attach.
type opencodeTerminalSession struct {
	server      opencodeServer
	release     func()
	sessionID   types.SessionId
	cwd         string
	launch      sessionLaunch
	openContext types.SessionOpenContext
}

// Argv is the terminal program attached to the session.
func (s opencodeTerminalSession) Argv() []string { return terminalArgv(s.server, s.sessionID, s.cwd) }

// Env is the variables the terminal program runs with.
func (s opencodeTerminalSession) Env() map[string]string { return s.server.ClientEnv() }

// sessionId is the session the terminal program attaches to.
func (s opencodeTerminalSession) sessionId() types.SessionId { return s.sessionID }

// Open drives the session; a session that restarts moves the terminal program to the fresh one.
func (s opencodeTerminalSession) Open(ctx context.Context, events types.SessionLinkEvents, relaunch types.TerminalRelaunch) (types.HeldSession, error) {
	follow := func(next types.SessionId) error {
		return relaunch(ctx, terminalArgv(s.server, next, s.cwd))
	}
	return driveSession(s.server, s.sessionID, s.cwd, s.launch, follow, events, s.openContext), nil
}

// Release gives the borrowed server back.
func (s opencodeTerminalSession) Release() { s.release() }
