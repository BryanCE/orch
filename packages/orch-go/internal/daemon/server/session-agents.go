package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	sharedsession "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// SessionDriver is the driver a harness runs on in form, or nil when the form's session is not orchd's or
// the harness declares no role for it.
func SessionDriver(adapter types.AgentAdapter, form types.FormId, environ func() []string) types.HeldSessionDriver {
	if types.FormSessionOwner(form) != "orchd" {
		return nil
	}
	var driver types.HeldSessionDriver
	switch form {
	case types.FormIdTui, types.FormIdOneshot:
	case types.FormIdAcp:
		if adapter.Acp != nil {
			driver = newAcpDriver(adapter.Acp, environ)
		}
	case types.FormIdServer:
		driver = adapter.Server
	}
	return driver
}

// requireSessionDriver is the driver a harness runs on in form; it fails when the harness has none.
func requireSessionDriver(adapter types.AgentAdapter, form types.FormId, environ func() []string) (types.HeldSessionDriver, error) {
	driver := SessionDriver(adapter, form, environ)
	if driver == nil {
		return nil, fmt.Errorf("harness %s has no %s form", adapter.Id, form)
	}
	return driver, nil
}

// TerminalAttach is the role that attaches a harness's terminal program to a session orchd holds, or nil
// when the harness's terminal program keeps its own session.
func TerminalAttach(adapter types.AgentAdapter) *types.TerminalAttachRole {
	if adapter.Server == nil {
		return nil
	}
	return adapter.Server.Terminal()
}

// sessionEntry is one session orchd holds for an agent, and how it ends.
type sessionEntry struct {
	// shared is true when the agent's recorded process runs other agents' sessions too, so a close ends the
	// session and never signals the process.
	shared bool
	// end closes the link, lets the process or the server go, and closes the screen. It returns once the
	// agent's own process has exited.
	end func(ctx context.Context) error
}

// heldSessions is the session orchd holds for each agent, keyed by agent. It is one orchd's own; the zero
// value holds none.
type heldSessions struct {
	mu      sync.Mutex
	entries map[string]*sessionEntry
}

func (h *heldSessions) get(key string) (*sessionEntry, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	entry, ok := h.entries[key]
	return entry, ok
}

func (h *heldSessions) set(key string, entry *sessionEntry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.entries == nil {
		h.entries = make(map[string]*sessionEntry)
	}
	h.entries[key] = entry
}

// remove drops the key's session when it is still entry.
func (h *heldSessions) remove(key string, entry *sessionEntry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.entries[key] == entry {
		delete(h.entries, key)
	}
}

// SharesProcess reports whether the agent's recorded process is shared with other agents' sessions.
func (h *heldSessions) SharesProcess(key string) bool {
	entry, ok := h.get(key)
	return ok && entry.shared
}

// End ends the session orchd holds for an agent, when it holds one.
func (h *heldSessions) End(ctx context.Context, key string) error {
	entry, ok := h.get(key)
	if !ok {
		return nil
	}
	return entry.end(ctx)
}

// holds reports whether orchd holds a session for the agent.
func (h *heldSessions) holds(key string) bool {
	_, ok := h.get(key)
	return ok
}

// EndAll ends every session orchd holds: orchd is going. The ends run together under ctx, and the
// errors of the ones that fail are joined.
func (h *heldSessions) EndAll(ctx context.Context) error {
	h.mu.Lock()
	keys := make([]string, 0, len(h.entries))
	for key := range h.entries {
		keys = append(keys, key)
	}
	h.mu.Unlock()
	slices.Sort(keys)
	_, errs := util.Concurrently(keys, func(_ int, key string) (struct{}, error) {
		return struct{}{}, h.End(ctx, key)
	})
	return errors.Join(errs...)
}

// setAsideSlot holds the session log set aside for a load that replays the whole conversation, until the
// load is kept or put back.
type setAsideSlot struct {
	current *agent.SetAsideLog
}

// sessionContext is what orchd lends a driver while it starts and opens an agent's session.
func sessionContext(state *DaemonState, key string) (types.SessionOpenContext, error) {
	_, err := state.Services.Settings.Current()
	if err != nil {
		return types.SessionOpenContext{}, err
	}
	return types.SessionOpenContext{
		Logger: state.Services.Logger.ForAgent(types.AgentId(key)),
		Settings: func() types.GlobalSettings {
			current, _ := state.Services.Settings.Current()
			return current
		},
		Pipes:   state.Pipes,
		Environ: state.Environ,
		Now:     state.Clock,
	}, nil
}

// sessionOpen is the open request for a new session, or for the existing one sessionID names.
func sessionOpen(cwd string, sessionID orchd.Optional[string]) types.SessionOpen {
	if !sessionID.Set {
		return types.SessionOpenNew{Cwd: cwd}
	}
	return types.SessionOpenExisting{Cwd: cwd, SessionId: types.SessionId(sessionID.Value)}
}

// publishTo hands an event orchd's own work raised to the daemon's notification path.
func publishTo(state *DaemonState) func(event types.NotifyEvent) {
	return func(event types.NotifyEvent) { PublishFromOrchd(state, event) }
}

// mergeEnv is base with extra's values added, extra winning where both set a name.
func mergeEnv(base, extra map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(extra))
	for name, value := range base {
		merged[name] = value
	}
	for name, value := range extra {
		merged[name] = value
	}
	return merged
}

// sessionLinkEvents is where an agent's session events go: its status and results, its questions, its log,
// and the screen orchd paints for it when the agent has no terminal of its own.
type sessionLinkEvents struct {
	state    *DaemonState
	key      string
	screen   *heldWriter
	setAside *setAsideSlot
	logger   types.Logger
	logPath  string
	// dispatchID is the delivery the running turn started from, or nil.
	dispatchID orchd.Optional[string]
}

// newSessionLinkEvents makes the event sink of one agent's session. screen is nil when the agent has no
// screen orchd paints.
func newSessionLinkEvents(state *DaemonState, key string, screen *heldWriter, setAside *setAsideSlot) *sessionLinkEvents {
	return &sessionLinkEvents{
		state:    state,
		key:      key,
		screen:   screen,
		setAside: setAside,
		logger:   state.Services.Logger.ForAgent(types.AgentId(key)),
		logPath:  headless.LogPathOf(string(state.Directory), key),
	}
}

// guarded runs one write for the session. A session can still speak after its agent's rows are gone, while
// it closes: what it says then is logged and dropped, never thrown into the session's own work.
func (events *sessionLinkEvents) guarded(what string, run func() error) {
	if err := run(); err != nil {
		events.logger.Warn("held-session.report-dropped", orchlog.Text("what", what), orchlog.Text("message", err.Error()))
	}
}

func (events *sessionLinkEvents) report(patch types.StatusPatch) {
	events.guarded("status", func() error {
		_, err := AcceptStatusReport(events.state.Work, events.state, events.state.Directory, events.state.Store.Get(), events.state.Control, events.key, patch, publishTo(events.state), events.state.Clock().UnixMilli())
		return err
	})
}

// OnTurnStarted records the delivery a turn started from, and reports the agent working.
func (events *sessionLinkEvents) OnTurnStarted(deliveryID types.DeliveryId) {
	if deliveryID != "" {
		id := string(deliveryID)
		events.dispatchID = orchd.Some(id)
	} else {
		events.dispatchID = orchd.Optional[string]{}
	}
	working := orchd.AgentStateWorking
	patch := types.StatusPatch{State: working}
	if events.dispatchID.Set {
		patch.DispatchId = events.dispatchID.PatchOrKeep()
	}
	events.report(patch)
}

// OnEntries appends the session's entries to its log, and paints each one that renders on the screen.
func (events *sessionLinkEvents) OnEntries(entries []orchd.SessionViewEntry) {
	if err := agent.AppendSessionEntries(events.logPath, entries); err != nil {
		events.logger.Error("held-session.append-failed", orchlog.Text("message", err.Error()))
		return
	}
	if events.screen == nil {
		return
	}
	for _, entry := range entries {
		if row := sharedsession.RenderViewEntry(entry); row != nil {
			events.screen.Write(*row + "\r\n")
		}
	}
}

// OnTurnEnded reports how a turn ended, and records its result when it finished done.
func (events *sessionLinkEvents) OnTurnEnded(outcome types.TurnOutcome, text string) {
	finished := types.Millis(events.state.Clock())
	state := outcome.State
	events.report(types.StatusPatch{State: state, LastError: outcome.Error.PatchOrKeep(), LastText: orchd.PatchSet(text), FinishedAt: orchd.PatchSet(finished)})
	if outcome.State == orchd.AgentStateDone {
		events.guarded("result", func() error {
			_, err := AcceptResultReport(events.state.Work, events.state, events.state.Directory, events.state.Store.Get(), events.key, types.ResultReport{Text: text, DispatchId: events.dispatchID.PatchOrKeep(), FinishedAt: finished}, events.state.Clock().UnixMilli())
			return err
		})
	}
}

// OnAsk records a tool call waiting for permission as a question, and reports the agent asking. It returns
// the question's id.
func (events *sessionLinkEvents) OnAsk(ask types.SessionAsk) string {
	id := types.QuestionId(util.RandomUUID())
	events.guarded("question", func() error {
		if err := events.state.Store.Get().RecordQuestion(events.state.Work, store.QuestionInput{
			ID:       id,
			AgentID:  types.AgentId(events.key),
			Question: ask.Title,
			AskedAt:  events.state.Clock().UnixMilli(),
			Options:  ask.Options,
		}, false); err != nil {
			return err
		}
		events.state.Waits.Question.Changed(events.key)
		return nil
	})
	asking := orchd.AgentStateAsking
	title := ask.Title
	events.report(types.StatusPatch{State: asking, BlockedMessage: orchd.PatchSet(title)})
	return string(id)
}

// OnAsksSettled reports the agent working again once no question waits.
func (events *sessionLinkEvents) OnAsksSettled() {
	working := orchd.AgentStateWorking
	events.report(types.StatusPatch{State: working, BlockedMessage: orchd.PatchReset[string]()})
}

// OnAskDropped drops a question the session no longer asks.
func (events *sessionLinkEvents) OnAskDropped(questionID types.QuestionId) {
	events.guarded("question", func() error {
		if err := events.state.Store.Get().DropQuestion(events.state.Work, string(questionID), events.state.Clock().UnixMilli()); err != nil {
			return err
		}
		events.state.Waits.Question.Changed(events.key)
		return nil
	})
}

// OnApplied acknowledges the outbox row a delivery came from.
func (events *sessionLinkEvents) OnApplied(deliveryID types.DeliveryId) {
	events.guarded("ack", func() error {
		_, err := AckOutboxRow(events.state.Work, events.state, deliveryID)
		return err
	})
}

// OnOutcome records what an agent did with one control command.
func (events *sessionLinkEvents) OnOutcome(outcome orchd.ControlOutcomeBody) {
	events.guarded("outcome", func() error {
		return RecordControlOutcome(events.state.Work, types.ControlOutcomeReport{ControlOutcomeBody: outcome, Key: events.key}, events.state.Store.Get(), events.state.Presence, events.state.Control, events.state.Clock)
	})
}

// OnError logs a session error and reports it as the agent's last error.
func (events *sessionLinkEvents) OnError(err error) {
	events.logger.Error("held-session.error", orchlog.Text("message", err.Error()))
	message := err.Error()
	events.report(types.StatusPatch{LastError: orchd.PatchSet(message)})
}

// OnLoad sets the session log aside, for a load that replays the whole conversation.
func (events *sessionLinkEvents) OnLoad() {
	slot, err := agent.SetAsideSessionLog(events.logPath)
	if err != nil {
		events.logger.Error("held-session.set-aside-failed", orchlog.Text("message", err.Error()))
		events.setAside.current = nil
		return
	}
	events.setAside.current = slot
}

// OnReset reports the agent idle on the fresh session a reset opened.
func (events *sessionLinkEvents) OnReset(newSessionID types.SessionId) {
	idle := orchd.AgentStateIdle
	id := string(newSessionID)
	events.report(types.StatusPatch{State: idle, SessionId: orchd.PatchSet(id), LastText: orchd.PatchReset[string](), LastError: orchd.PatchReset[string](), FinishedAt: orchd.PatchReset[float64](), BlockedMessage: orchd.PatchReset[string]()})
}

// reportAttached is the step after a link is attached and the session log open: the agent reports idle on its session.
func reportAttached(ctx context.Context, state *DaemonState, key string, link types.AgentLink, sessionID types.SessionId) error {
	db := state.Store.Get()
	logPath := headless.LogPathOf(string(state.Directory), key)
	attached, err := state.Links.AttachLink(ctx, db, state.Presence, key, link)
	if err != nil {
		return err
	}
	AgentStatusChanged(state, attached)
	if err := agent.OpenSessionLog(logPath); err != nil {
		return err
	}
	idle := orchd.AgentStateIdle
	_, err = AcceptStatusReport(ctx, state, state.Directory, db, state.Control, key, types.StatusPatch{State: idle, SessionId: orchd.PatchSet(string(sessionID)), SessionPath: orchd.PatchSet(logPath)}, publishTo(state), state.Clock().UnixMilli())
	return err
}

// StartSessionAgent starts one agent in a form whose session orchd holds, and returns where it runs. The
// driver starts the agent's own process or lends a shared one. sessionID nil opens a new session; otherwise
// it opens that one. A load that replays the whole conversation sets the session log aside and writes it
// anew; a load that fails puts it back. recording says whether the agent is new or exists.
func StartSessionAgent(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, opts types.BackendSpawnOpts, sessionID orchd.Optional[string], recording held.HeldRecording) (backends.LaunchedAgent, error) {
	driver, err := requireSessionDriver(adapter, opts.Form, state.Environ)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	key, err := held.HeldKeyOf(adapter, opts)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	if state.Sessions.holds(key) {
		return backends.LaunchedAgent{}, fmt.Errorf("a session is already held for %s", key)
	}
	db := state.Store.Get()
	background := context.WithoutCancel(ctx)
	sessionCtx, err := sessionContext(state, key)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	logger := sessionCtx.Logger
	connection, err := driver.Connect(ctx, opts, held.HeldAgentEnv(opts), sessionCtx)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	process := connection.Process()
	initialSettings := sessionCtx.Settings()
	cols, rows := initialSettings.Pty.Cols, initialSettings.Pty.Rows
	var screen *heldWriter
	launched, err := held.RecordHeld(ctx, state.Here, state.Records(), recording, adapter, opts, key, process.Pid, state.Clock)
	if err == nil {
		screen, err = state.Held.openScreen(key, types.PtyScreenSize{Cols: cols, Rows: rows})
	}
	if err != nil {
		process.Release()
		return backends.LaunchedAgent{}, err
	}

	setAside := &setAsideSlot{}
	ending := &heldEnding{state: state, key: key, logger: logger, background: background, db: db, settings: sessionCtx.Settings, process: process, screen: screen}
	process.OnStderr(func(text string) {
		logger.Warn("held-session.stderr", orchlog.Text("text", text))
	})
	ending.entry = &sessionEntry{shared: process.Shared}
	ending.entry.end = ending.end
	state.Sessions.set(key, ending.entry)
	go func() {
		<-process.Exited
		ending.finish()
	}()

	opened, err := ending.openSession(ctx, connection, opts, sessionID, setAside)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	if err := ending.settleOpened(ctx, opened); err != nil {
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}

// heldEnding is how one held agent ends: its process, its session and the link that carries it, and the steps that close them.
type heldEnding struct {
	state      *DaemonState
	key        string
	logger     types.Logger
	background context.Context
	db         *store.Store
	settings   func() types.GlobalSettings
	process    types.SessionProcess
	screen     *heldWriter
	entry      *sessionEntry

	mu       sync.Mutex
	link     types.AgentLink
	session  *types.HeldSession
	finished bool
}

// end closes the session, then releases the process and waits for it to exit when it is not shared.
func (e *heldEnding) end(endCtx context.Context) error {
	e.mu.Lock()
	current := e.session
	e.mu.Unlock()
	// The session closes before its process goes, so the harness sees a clean close; a harness that does
	// not finish closing within the wait is ended anyway.
	if current != nil {
		e.closeSession(endCtx, current)
	}
	e.process.Release()
	if !e.process.Shared {
		<-e.process.Exited
	}
	e.finish()
	return nil
}

// closeSession closes the session, and returns once it closes, the process exits or the close timeout passes.
func (e *heldEnding) closeSession(endCtx context.Context, session *types.HeldSession) {
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		if err := session.Close(endCtx); err != nil {
			e.logger.Warn("held-session.close-failed", orchlog.Text("message", err.Error()))
		}
	}()
	select {
	case <-closed:
	case <-e.process.Exited:
	case <-time.After(time.Duration(e.settings().Timeouts.SessionCloseMS) * time.Millisecond):
	}
}

// finish ends the held agent once: it leaves the held sessions, detaches its link and closes its screen.
func (e *heldEnding) finish() {
	e.mu.Lock()
	if e.finished {
		e.mu.Unlock()
		return
	}
	e.finished = true
	current := e.link
	e.mu.Unlock()
	e.state.Sessions.remove(e.key, e.entry)
	e.step("detach", func() error {
		e.detachCurrentLink(current)
		return nil
	})
	e.step("screen", func() error {
		e.screen.close()
		return nil
	})
}

// step runs one step of the ending. A step that fails is logged, and the steps after it still run.
func (e *heldEnding) step(name string, run func() error) {
	if err := run(); err != nil {
		e.logger.Warn("held-session.exit", orchlog.Text("step", name), orchlog.Text("message", err.Error()))
	}
}

// detachCurrentLink releases the link the agent holds, when there is one.
func (e *heldEnding) detachCurrentLink(current types.AgentLink) {
	if current != nil {
		if released := e.state.Links.DetachLink(e.background, e.db, e.state.Presence, e.key, current); released != nil {
			AgentStatusChanged(e.state, *released)
		}
	}
}

// openSession opens the agent's session in its process. A failed open ends the process and puts back the session log it set aside; a kept one is written anew.
func (e *heldEnding) openSession(ctx context.Context, connection types.SessionConnection, opts types.BackendSpawnOpts, sessionID orchd.Optional[string], setAside *setAsideSlot) (types.HeldSession, error) {
	cwd, err := held.HeldCwd(opts)
	var opened types.HeldSession
	if err == nil {
		opened, err = connection.Open(ctx, sessionOpen(cwd, sessionID), newSessionLinkEvents(e.state, e.key, e.screen, setAside))
	}
	if err != nil {
		e.process.Release()
		e.finish()
		if setAside.current != nil {
			if restoreErr := setAside.current.Restore(); restoreErr != nil {
				err = errors.Join(err, fmt.Errorf("restore session log: %w", restoreErr))
			}
		}
		return types.HeldSession{}, err
	}
	if setAside.current != nil {
		if err := setAside.current.Keep(); err != nil {
			return types.HeldSession{}, err
		}
	}
	return opened, nil
}

// settleOpened records the opened session and its link, then reports the agent attached. When the process ended while the session opened, the link is closed instead and nothing stays attached.
func (e *heldEnding) settleOpened(ctx context.Context, opened types.HeldSession) error {
	e.mu.Lock()
	e.session = &opened
	e.link = opened.Link
	alreadyFinished := e.finished
	e.mu.Unlock()
	if alreadyFinished {
		opened.Link.Close()
		return nil
	}
	return reportAttached(ctx, e.state, e.key, opened.Link, opened.SessionId)
}

// terminalControl is what a terminal agent's session lends its terminal: the relaunch that starts its
// terminal program on a fresh session.
type terminalControl struct {
	state   *DaemonState
	adapter types.AgentAdapter
	key     string
	// quit is the text the harness quits its terminal program on, or absent when it declares none.
	quit orchd.Optional[string]
	opts types.BackendSpawnOpts
}

// relaunch starts the terminal program argv through the text its harness quits on.
func (terminal terminalControl) Relaunch(ctx context.Context, argv []string) error {
	if !terminal.quit.Set {
		return fmt.Errorf("harness %s declares no text that quits its terminal program", terminal.adapter.Id)
	}
	here, err := processplace.PlaceHere(ctx, terminal.state.Here, terminal.state.Store.Get(), terminal.key)
	if err != nil {
		return err
	}
	return RelaunchTerminal(ctx, terminal.state, here, terminal.quit.Value, argv, terminal.opts)
}

// adoptTerminal drives a terminal agent's session once the agent is recorded: a reset relaunches its
// terminal program on a fresh session, through the text its harness quits on.
func adoptTerminal(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, key string, session *types.TerminalSession, opts types.BackendSpawnOpts) error {
	if state.Sessions.holds(key) {
		return fmt.Errorf("a session is already held for %s", key)
	}
	db := state.Store.Get()
	var quit orchd.Optional[string]
	if adapter.LifecycleControl != nil {
		if command := adapter.LifecycleControl.LifecycleCmd(types.LifecycleVerbRestart); command != nil {
			quit = orchd.Some(command.Text)
		}
	}
	terminal := terminalControl{state: state, adapter: adapter, key: key, quit: quit, opts: opts}
	opened, err := session.Open(ctx, newSessionLinkEvents(state, key, nil, &setAsideSlot{}), terminal.Relaunch)
	if err != nil {
		session.Release()
		return err
	}
	link := opened.Link
	var mu sync.Mutex
	ended := false
	var entry *sessionEntry
	entry = &sessionEntry{
		// The agent's process is its terminal; the server it borrows is only handed back.
		shared: false,
		end: func(endCtx context.Context) error {
			mu.Lock()
			if ended {
				mu.Unlock()
				return nil
			}
			ended = true
			mu.Unlock()
			if released := state.Links.DetachLink(endCtx, db, state.Presence, key, link); released != nil {
				AgentStatusChanged(state, *released)
			}
			state.Sessions.remove(key, entry)
			if err := opened.Close(endCtx); err != nil {
				return err
			}
			session.Release()
			return nil
		},
	}
	state.Sessions.set(key, entry)
	return reportAttached(ctx, state, key, link, opened.SessionId)
}

// PrepareTerminal opens a terminal agent's session on its harness's server: a fresh one, or the one
// sessionID names. What the terminal runs and needs comes back with it.
func PrepareTerminal(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, role *types.TerminalAttachRole, opts types.BackendSpawnOpts, sessionID orchd.Optional[string]) (*types.PreparedTerminal, error) {
	key, err := held.HeldKeyOf(adapter, opts)
	if err != nil {
		return nil, err
	}
	// The terminal's own environment holds the server's credential; the agent's tools never get it.
	clientEnv := role.ClientEnv()
	env := map[string]string{}
	for name, value := range held.HeldAgentEnv(opts) {
		if _, owned := clientEnv[name]; !owned {
			env[name] = value
		}
	}
	sessionCtx, err := sessionContext(state, key)
	if err != nil {
		return nil, err
	}
	cwd, err := held.HeldCwd(opts)
	if err != nil {
		return nil, err
	}
	session, err := role.Attach(ctx, opts, env, sessionOpen(cwd, sessionID), sessionCtx)
	if err != nil {
		return nil, err
	}
	launched := opts
	launched.Env = mergeEnv(opts.Env, session.Env)
	return &types.PreparedTerminal{
		Program: session.Argv,
		Env:     session.Env,
		Opts:    launched,
		Adopt: func(ctx context.Context) error {
			return adoptTerminal(ctx, state, adapter, key, session, launched)
		},
		Abandon: session.Release,
	}, nil
}

// StartAttachedTerminal starts a terminal agent in a PTY orchd holds, its terminal program attached to its
// session on the harness's server: the one sessionID names, or a fresh one.
func StartAttachedTerminal(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, role *types.TerminalAttachRole, opts types.BackendSpawnOpts, sessionID orchd.Optional[string], recording held.HeldRecording) (backends.LaunchedAgent, error) {
	prepared, err := PrepareTerminal(ctx, state, adapter, role, opts, sessionID)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	program := prepared.Program
	if len(program) == 0 {
		prepared.Abandon()
		return backends.LaunchedAgent{}, fmt.Errorf("harness %s gave an empty terminal program", adapter.Id)
	}
	launched, err := held.StartHeldAgent(ctx, state.Here, state.Records(), state.Held, adapter, prepared.Opts, recording, &held.HeldProgram{File: program[0], Args: program[1:]}, state.Environ, state.Clock)
	if err != nil {
		prepared.Abandon()
		return backends.LaunchedAgent{}, err
	}
	if err := prepared.Adopt(ctx); err != nil {
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}

// TerminalPreparer is the spawn path's preparer: a terminal agent whose harness attaches its terminal program
// to a server orchd holds gets its session first.
func TerminalPreparer(state *DaemonState) types.TerminalPreparer {
	return func(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (*types.PreparedTerminal, error) {
		role := TerminalAttach(adapter)
		if role == nil || types.FormStdio(opts.Form) != types.StdioKindTerminal {
			return nil, nil
		}
		return PrepareTerminal(ctx, state, adapter, role, opts, orchd.Optional[string]{})
	}
}

// TerminalClientEnv is the credential a terminal agent's environment needs for its harness's server, in a
// form whose terminal program attaches to one.
func TerminalClientEnv(adapter types.AgentAdapter, form *types.FormId) map[string]string {
	role := TerminalAttach(adapter)
	if role == nil || form == nil || types.FormStdio(*form) != types.StdioKindTerminal {
		return map[string]string{}
	}
	return role.ClientEnv()
}
