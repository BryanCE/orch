package types

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// TurnOutcome describes how a turn ended, in presence terms.
type TurnOutcome struct {
	State orchd.AgentState       `json:"state"`
	Error orchd.Optional[string] `json:"error"`
}

// SessionAsk is a tool call waiting for permission.
type SessionAsk struct {
	ToolCallId ToolCallId             `json:"toolCallId"`
	Title      string                 `json:"title"`
	Options    []orchd.QuestionOption `json:"options"`
}

// DeliveryEvents receives what became of one control delivery: applied, its outcome, or an error.
type DeliveryEvents interface {
	OnApplied(deliveryId DeliveryId)
	OnOutcome(outcome orchd.ControlOutcomeBody)
	OnError(error error)
}

// SessionLinkEvents receives transcript, turn, permission and delivery events from a held session.
type SessionLinkEvents interface {
	DeliveryEvents
	OnTurnStarted(deliveryId DeliveryId)
	OnEntries(entries []orchd.SessionViewEntry)
	OnTurnEnded(outcome TurnOutcome, text string)
	OnAsk(ask SessionAsk) string
	OnAsksSettled()
	OnAskDropped(questionId QuestionId)
	OnLoad()
	OnReset(sessionId SessionId)
}

// sessionOpenKind identifies a session-open variant.
type sessionOpenKind string

const (
	sessionOpenKindNew      sessionOpenKind = "new"
	sessionOpenKindExisting sessionOpenKind = "existing"
)

// SessionOpen is a tagged session-open request.
type SessionOpen interface {
	Kind() sessionOpenKind
}

// SessionOpenNew opens a new conversation.
type SessionOpenNew struct {
	Cwd string `json:"cwd"`
}

// Kind identifies this as a new session.
func (SessionOpenNew) Kind() sessionOpenKind { return sessionOpenKindNew }

// SessionOpenExisting opens the conversation named by a recorded session id.
type SessionOpenExisting struct {
	Cwd       string    `json:"cwd"`
	SessionId SessionId `json:"sessionId"`
}

// Kind identifies this as an existing session.
func (SessionOpenExisting) Kind() sessionOpenKind { return sessionOpenKindExisting }

// SessionOpenContext is what orchd lends a driver while it starts and opens a session.
type SessionOpenContext struct {
	Logger   Logger                `json:"-"`
	Settings func() GlobalSettings `json:"-"`
	Pipes    PipesProvider         `json:"-"`
	// Environ is the process environment the root captured.
	Environ func() []string `json:"-"`
	// Now is the process clock the root captured.
	Now func() time.Time `json:"-"`
}

// HeldSession is a session open in a held process.
type HeldSession struct {
	Link      AgentLink                       `json:"-"`
	SessionId SessionId                       `json:"sessionId"`
	Close     func(ctx context.Context) error `json:"-"`
}

// SessionProcess is the process a held session runs in.
type SessionProcess struct {
	Pid      int64                            `json:"pid"`
	Exited   <-chan struct{}                  `json:"-"`
	Shared   bool                             `json:"shared"`
	OnStderr func(listener func(text string)) `json:"-"`
	Release  func()                           `json:"-"`
}

// SessionConnection is a process ready for one agent's session: Process describes it, and Open drives one session on it.
type SessionConnection struct {
	Process func() SessionProcess
	Open    func(ctx context.Context, open SessionOpen, events SessionLinkEvents) (HeldSession, error)
}

// connectionOperations is what a process ready for one agent's session does.
type connectionOperations interface {
	Process() SessionProcess
	Open(ctx context.Context, open SessionOpen, events SessionLinkEvents) (HeldSession, error)
}

// LendConnection lends a connection's operations as a SessionConnection.
func LendConnection(connection connectionOperations) SessionConnection {
	return SessionConnection{Process: connection.Process, Open: connection.Open}
}

// TerminalRelaunch starts the agent's terminal program argv on a fresh session.
type TerminalRelaunch func(ctx context.Context, argv []string) error

// TerminalSession is one agent's session on a harness server: the terminal program that attaches to it
// and the env it runs with, the session id, Open that drives the session (relaunch moves the terminal
// program to a fresh one), and Release that gives the borrowed server back.
type TerminalSession struct {
	Argv      []string
	Env       map[string]string
	SessionId SessionId
	Open      func(ctx context.Context, events SessionLinkEvents, relaunch TerminalRelaunch) (HeldSession, error)
	Release   func()
}

// TerminalAttachRole attaches a harness terminal program to a held session: ClientEnv is the variables a
// client of the harness's server needs, Attach opens a session and gives the program that attaches to it.
type TerminalAttachRole struct {
	ClientEnv func() map[string]string
	Attach    func(ctx context.Context, opts BackendSpawnOpts, env map[string]string, open SessionOpen, context SessionOpenContext) (*TerminalSession, error)
}

// PreparedTerminal describes a terminal agent's session, opened before its terminal program starts: the
// program, the env it runs with, the launch options, and the two ends: Adopt drives the session once the agent
// is recorded, Abandon hands the session back when the launch fails.
type PreparedTerminal struct {
	Program []string
	Env     map[string]string
	Opts    BackendSpawnOpts
	Adopt   func(ctx context.Context) error
	Abandon func()
}

// TerminalPreparer opens a terminal agent's session when its harness terminal attaches to a server, or gives
// nil when the agent has no such terminal.
type TerminalPreparer func(ctx context.Context, adapter AgentAdapter, opts BackendSpawnOpts) (*PreparedTerminal, error)

// DriverIdentity identifies a driver's probe response.
type DriverIdentity struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// HeldSessionDriver describes how a harness runs in a form whose session orchd holds.
type HeldSessionDriver interface {
	Connect(ctx context.Context, opts BackendSpawnOpts, env map[string]string, context SessionOpenContext) (SessionConnection, error)
	SharesSessions() bool
	Reopens(ctx context.Context, pipes PipesProvider, settings OrchSettings) (bool, error)
	Probe(ctx context.Context, context SessionOpenContext) (DriverIdentity, error)
	Terminal() *TerminalAttachRole
}
