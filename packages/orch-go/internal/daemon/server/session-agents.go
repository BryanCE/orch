package server

import (
	"context"
	"errors"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"slices"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	sharedsession "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// sessionDrivers is the driver each form whose session orchd holds runs on, from the role the harness declares.
var sessionDrivers = map[types.FormId]func(adapter types.AgentAdapter) types.HeldSessionDriver{
	types.FormIdTui:     func(types.AgentAdapter) types.HeldSessionDriver { return nil },
	types.FormIdOneshot: func(types.AgentAdapter) types.HeldSessionDriver { return nil },
	types.FormIdAcp: func(adapter types.AgentAdapter) types.HeldSessionDriver {
		if adapter.Acp == nil {
			return nil
		}
		return AcpDriver(adapter.Acp)
	},
	types.FormIdServer: func(adapter types.AgentAdapter) types.HeldSessionDriver { return adapter.Server },
}

// SessionDriver is the driver a harness runs on in form, or nil when the form's session is not orchd's or
// the harness declares no role for it.
func SessionDriver(adapter types.AgentAdapter, form types.FormId) types.HeldSessionDriver {
	if types.FormSessionOwner(form) != "orchd" {
		return nil
	}
	return sessionDrivers[form](adapter)
}

// RequireSessionDriver is the driver a harness runs on in form; it fails when the harness has none.
func RequireSessionDriver(adapter types.AgentAdapter, form types.FormId) (types.HeldSessionDriver, error) {
	driver := SessionDriver(adapter, form)
	if driver == nil {
		return nil, fmt.Errorf("harness %s has no %s form", adapter.Id, form)
	}
	return driver, nil
}

// TerminalAttach is the role that attaches a harness's terminal program to a session orchd holds, or nil
// when the harness's terminal program keeps its own session.
func TerminalAttach(adapter types.AgentAdapter) types.TerminalAttachRole {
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

// heldSessions is the session orchd holds for each agent. It is daemon-only state, read and written under heldSessionsMu.
var (
	heldSessionsMu sync.Mutex
	heldSessions   = map[string]*sessionEntry{}
)

func heldSession(key string) (*sessionEntry, bool) {
	heldSessionsMu.Lock()
	defer heldSessionsMu.Unlock()
	entry, ok := heldSessions[key]
	return entry, ok
}

func setHeldSession(key string, entry *sessionEntry) {
	heldSessionsMu.Lock()
	defer heldSessionsMu.Unlock()
	heldSessions[key] = entry
}

// removeHeldSession drops the key's session when it is still entry.
func removeHeldSession(key string, entry *sessionEntry) {
	heldSessionsMu.Lock()
	defer heldSessionsMu.Unlock()
	if heldSessions[key] == entry {
		delete(heldSessions, key)
	}
}

// SharesProcess reports whether the agent's recorded process is shared with other agents' sessions.
func SharesProcess(key string) bool {
	entry, ok := heldSession(key)
	return ok && entry.shared
}

// EndSessionAgent ends the session orchd holds for an agent, when it holds one.
func EndSessionAgent(ctx context.Context, key string) error {
	entry, ok := heldSession(key)
	if !ok {
		return nil
	}
	return entry.end(ctx)
}

// HoldsSession reports whether orchd holds a session for the agent.
func HoldsSession(key string) bool {
	_, ok := heldSession(key)
	return ok
}

// EndSessionAgents ends every session orchd holds: orchd is going. The ends run together under ctx, and the
// errors of the ones that fail are joined.
func EndSessionAgents(ctx context.Context) error {
	heldSessionsMu.Lock()
	keys := make([]string, 0, len(heldSessions))
	for key := range heldSessions {
		keys = append(keys, key)
	}
	heldSessionsMu.Unlock()
	slices.Sort(keys)
	_, errs := util.Concurrently(keys, func(_ int, key string) (struct{}, error) {
		return struct{}{}, EndSessionAgent(ctx, key)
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
		Logger: state.Services.Logger.ForAgent(key),
		Settings: func() types.GlobalSettings {
			current, _ := state.Services.Settings.Current()
			return current
		},
		Pipes: state.Pipes,
	}, nil
}

// sessionOpen is the open request for a new session, or for the existing one sessionID names.
func sessionOpen(cwd string, sessionID *string) types.SessionOpen {
	if sessionID == nil {
		return types.SessionOpenNew{Cwd: cwd}
	}
	return types.SessionOpenExisting{Cwd: cwd, SessionId: *sessionID}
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
	screen   types.PtyScreen
	setAside *setAsideSlot
	logger   types.Logger
	logPath  string
	// dispatchID is the delivery the running turn started from, or nil.
	dispatchID *string
}

// newSessionLinkEvents makes the event sink of one agent's session. screen is nil when the agent has no
// screen orchd paints.
func newSessionLinkEvents(state *DaemonState, key string, screen types.PtyScreen, setAside *setAsideSlot) *sessionLinkEvents {
	return &sessionLinkEvents{
		state:    state,
		key:      key,
		screen:   screen,
		setAside: setAside,
		logger:   state.Services.Logger.ForAgent(key),
		logPath:  registry.LogPathOf(string(state.Directory), key),
	}
}

// guarded runs one write for the session. A session can still speak after its agent's rows are gone, while
// it closes: what it says then is logged and dropped, never thrown into the session's own work.
func (events *sessionLinkEvents) guarded(what string, run func() error) {
	if err := run(); err != nil {
		events.logger.Warn("held-session.report-dropped", orchlog.Text("what", what), orchlog.Text("message", util.ErrorMessage(err)))
	}
}

func (events *sessionLinkEvents) report(patch types.StatusPatch) {
	events.guarded("status", func() error {
		_, err := AcceptStatusReport(events.state, context.Background(), events.state.Directory, events.state.Store.Get(), events.state.Control, events.key, patch, publishTo(events.state), time.Now().UnixMilli())
		return err
	})
}

// OnTurnStarted records the delivery a turn started from, and reports the agent working.
func (events *sessionLinkEvents) OnTurnStarted(deliveryID string) {
	if deliveryID != "" {
		id := deliveryID
		events.dispatchID = &id
	} else {
		events.dispatchID = nil
	}
	working := orchd.AgentStateWorking
	patch := types.StatusPatch{State: &working}
	if events.dispatchID != nil {
		patch.DispatchId = orchd.PatchSetOrKeep(events.dispatchID)
	}
	events.report(patch)
}

// OnEntries appends the session's entries to its log, and paints each one that renders on the screen.
func (events *sessionLinkEvents) OnEntries(entries []orchd.SessionViewEntry) {
	if err := agent.AppendSessionEntries(events.logPath, entries); err != nil {
		events.logger.Error("held-session.append-failed", orchlog.Text("message", util.ErrorMessage(err)))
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
	finished := float64(time.Now().UnixMilli())
	state := outcome.State
	events.report(types.StatusPatch{State: &state, LastError: orchd.PatchSetOrKeep(outcome.Error), LastText: orchd.PatchSet(text), FinishedAt: orchd.PatchSet(finished)})
	if outcome.State == orchd.AgentStateDone {
		events.guarded("result", func() error {
			_, err := AcceptResultReport(events.state, context.Background(), events.state.Directory, events.state.Store.Get(), events.key, types.ResultReport{Text: text, DispatchId: orchd.PatchSetOrKeep(events.dispatchID), FinishedAt: finished}, time.Now().UnixMilli())
			return err
		})
	}
}

// OnAsk records a tool call waiting for permission as a question, and reports the agent asking. It returns
// the question's id.
func (events *sessionLinkEvents) OnAsk(ask types.SessionAsk) string {
	id := util.RandomUUID()
	events.guarded("question", func() error {
		if err := events.state.Store.Get().RecordQuestion(context.Background(), store.QuestionInput{
			ID:       id,
			AgentID:  events.key,
			Question: ask.Title,
			AskedAt:  time.Now().UnixMilli(),
			Options:  ask.Options,
		}, false); err != nil {
			return err
		}
		QuestionWaiters.Changed(events.key)
		return nil
	})
	asking := orchd.AgentStateAsking
	title := ask.Title
	events.report(types.StatusPatch{State: &asking, BlockedMessage: orchd.PatchSet(title)})
	return id
}

// OnAsksSettled reports the agent working again once no question waits.
func (events *sessionLinkEvents) OnAsksSettled() {
	working := orchd.AgentStateWorking
	events.report(types.StatusPatch{State: &working, BlockedMessage: orchd.PatchReset[string]()})
}

// OnAskDropped drops a question the session no longer asks.
func (events *sessionLinkEvents) OnAskDropped(questionID string) {
	events.guarded("question", func() error {
		if err := events.state.Store.Get().DropQuestion(context.Background(), questionID, time.Now().UnixMilli()); err != nil {
			return err
		}
		QuestionWaiters.Changed(events.key)
		return nil
	})
}

// OnApplied acknowledges the outbox row a delivery came from.
func (events *sessionLinkEvents) OnApplied(deliveryID string) {
	events.guarded("ack", func() error {
		_, err := AckOutboxRow(context.Background(), events.state, deliveryID)
		return err
	})
}

// OnOutcome records what an agent did with one control command.
func (events *sessionLinkEvents) OnOutcome(outcome types.ControlOutcome) {
	events.guarded("outcome", func() error {
		return RecordControlOutcome(context.Background(), events.state.Directory, types.ControlOutcomeReport{ControlOutcome: outcome, Key: events.key}, events.state.Store.Get(), events.state.Presence, events.state.Control, time.Now)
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
		events.logger.Error("held-session.set-aside-failed", orchlog.Text("message", util.ErrorMessage(err)))
		events.setAside.current = nil
		return
	}
	events.setAside.current = slot
}

// OnReset reports the agent idle on the fresh session a reset opened.
func (events *sessionLinkEvents) OnReset(newSessionID string) {
	idle := orchd.AgentStateIdle
	id := newSessionID
	events.report(types.StatusPatch{State: &idle, SessionId: orchd.PatchSet(id), LastText: orchd.PatchReset[string](), LastError: orchd.PatchReset[string](), FinishedAt: orchd.PatchReset[float64](), BlockedMessage: orchd.PatchReset[string]()})
}

// reportAttached is the step after a link is attached and the session log open: the agent reports idle on its session.
func reportAttached(ctx context.Context, state *DaemonState, key string, link types.AgentLink, sessionID string) error {
	db := state.Store.Get()
	logPath := registry.LogPathOf(string(state.Directory), key)
	attached, err := links.AttachLink(ctx, db, key, link)
	if err != nil {
		return err
	}
	AgentStatusChanged(state, attached)
	if err := agent.OpenSessionLog(logPath); err != nil {
		return err
	}
	idle := orchd.AgentStateIdle
	_, err = AcceptStatusReport(state, ctx, state.Directory, db, state.Control, key, types.StatusPatch{State: &idle, SessionId: orchd.PatchSet(sessionID), SessionPath: orchd.PatchSet(logPath)}, publishTo(state), time.Now().UnixMilli())
	return err
}

// StartSessionAgent starts one agent in a form whose session orchd holds, and returns where it runs. The
// driver starts the agent's own process or lends a shared one. sessionID nil opens a new session; otherwise
// it opens that one. A load that replays the whole conversation sets the session log aside and writes it
// anew; a load that fails puts it back. recording says whether the agent is new or exists.
func StartSessionAgent(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, opts types.BackendSpawnOpts, sessionID *string, recording registry.HeldRecording) (backends.LaunchedAgent, error) {
	driver, err := RequireSessionDriver(adapter, opts.Form)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	key, err := registry.HeldKeyOf(adapter, opts)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	if HoldsSession(key) {
		return backends.LaunchedAgent{}, fmt.Errorf("a session is already held for %s", key)
	}
	db := state.Store.Get()
	background := context.WithoutCancel(ctx)
	sessionCtx, err := sessionContext(state, key)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	logger := sessionCtx.Logger
	connection, err := driver.Connect(ctx, opts, registry.HeldAgentEnv(opts), sessionCtx)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	process := connection.Process()
	initialSettings := sessionCtx.Settings()
	cols, rows := initialSettings.Pty.Cols, initialSettings.Pty.Rows
	var screen types.PtyScreen
	launched, err := registry.RecordHeld(ctx, state.Records(), recording, adapter, opts, key, process.Pid)
	if err == nil {
		screen, err = state.Held.OpenScreen(key, types.PtyScreenSize{Cols: cols, Rows: rows})
	}
	if err != nil {
		process.Release()
		return backends.LaunchedAgent{}, err
	}

	var (
		mu       sync.Mutex
		link     types.AgentLink
		session  *types.HeldSession
		finished bool
	)
	setAside := &setAsideSlot{}
	process.OnStderr(func(text string) {
		logger.Warn("held-session.stderr", orchlog.Text("text", text))
	})
	// One step of the ending that fails is logged, and the steps after it still run.
	step := func(name string, run func() error) {
		if err := run(); err != nil {
			logger.Warn("held-session.exit", orchlog.Text("step", name), orchlog.Text("message", util.ErrorMessage(err)))
		}
	}
	var entry *sessionEntry
	finish := func() {
		mu.Lock()
		if finished {
			mu.Unlock()
			return
		}
		finished = true
		current := link
		mu.Unlock()
		removeHeldSession(key, entry)
		step("detach", func() error {
			if current != nil {
				if released := links.DetachLink(background, db, key, current); released != nil {
					AgentStatusChanged(state, *released)
				}
			}
			return nil
		})
		step("screen", func() error {
			screen.Close()
			return nil
		})
	}
	entry = &sessionEntry{shared: process.Shared}
	entry.end = func(endCtx context.Context) error {
		mu.Lock()
		current := session
		mu.Unlock()
		// The session closes before its process goes, so the harness sees a clean close; a harness that does
		// not finish closing within the wait is ended anyway.
		if current != nil {
			closed := make(chan struct{})
			go func() {
				defer close(closed)
				if err := current.Close(endCtx); err != nil {
					logger.Warn("held-session.close-failed", orchlog.Text("message", util.ErrorMessage(err)))
				}
			}()
			select {
			case <-closed:
			case <-process.Exited:
			case <-time.After(time.Duration(sessionCtx.Settings().Timeouts.SessionCloseMS) * time.Millisecond):
			}
		}
		process.Release()
		if !process.Shared {
			<-process.Exited
		}
		finish()
		return nil
	}
	setHeldSession(key, entry)
	go func() {
		<-process.Exited
		finish()
	}()

	cwd, err := registry.HeldCwd(opts)
	var opened types.HeldSession
	if err == nil {
		opened, err = connection.Open(ctx, sessionOpen(cwd, sessionID), newSessionLinkEvents(state, key, screen, setAside))
	}
	if err != nil {
		process.Release()
		finish()
		if setAside.current != nil {
			_ = setAside.current.Restore()
		}
		return backends.LaunchedAgent{}, err
	}
	if setAside.current != nil {
		if err := setAside.current.Keep(); err != nil {
			return backends.LaunchedAgent{}, err
		}
	}
	mu.Lock()
	session = &opened
	link = opened.Link
	alreadyFinished := finished
	mu.Unlock()
	// The process may have ended while its session opened: then nothing stays attached to it.
	if alreadyFinished {
		link.Close()
		return launched, nil
	}
	if err := reportAttached(ctx, state, key, link, opened.SessionId); err != nil {
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}

// terminalControl is what a terminal agent's session lends its terminal: the relaunch that starts its
// terminal program on a fresh session.
type terminalControl struct {
	state   *DaemonState
	adapter types.AgentAdapter
	key     string
	// quit is the text the harness quits its terminal program on, or nil when it declares none.
	quit *string
	opts types.BackendSpawnOpts
}

// Relaunch starts the terminal program argv through the text its harness quits on.
func (terminal terminalControl) Relaunch(ctx context.Context, argv []string) error {
	if terminal.quit == nil {
		return fmt.Errorf("harness %s declares no text that quits its terminal program", terminal.adapter.Id)
	}
	here, err := processplace.PlaceHere(ctx, terminal.state.Store.Get(), terminal.key)
	if err != nil {
		return err
	}
	return RelaunchTerminal(ctx, terminal.state, here, *terminal.quit, argv, terminal.opts)
}

// adoptTerminal drives a terminal agent's session once the agent is recorded: a reset relaunches its
// terminal program on a fresh session, through the text its harness quits on.
func adoptTerminal(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, key string, session types.TerminalSession, opts types.BackendSpawnOpts) error {
	if HoldsSession(key) {
		return fmt.Errorf("a session is already held for %s", key)
	}
	db := state.Store.Get()
	var quit *string
	if adapter.LifecycleControl != nil {
		if command := adapter.LifecycleControl.LifecycleCmd(types.LifecycleVerbRestart); command != nil {
			text := command.Text
			quit = &text
		}
	}
	terminal := terminalControl{state: state, adapter: adapter, key: key, quit: quit, opts: opts}
	opened, err := session.Open(ctx, newSessionLinkEvents(state, key, nil, &setAsideSlot{}), terminal)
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
			if released := links.DetachLink(endCtx, db, key, link); released != nil {
				AgentStatusChanged(state, *released)
			}
			removeHeldSession(key, entry)
			if err := opened.Close(endCtx); err != nil {
				return err
			}
			session.Release()
			return nil
		},
	}
	setHeldSession(key, entry)
	return reportAttached(ctx, state, key, link, opened.SessionId)
}

// preparedTerminal is a terminal agent's session, opened before its terminal program starts.
type preparedTerminal struct {
	program []string
	env     map[string]string
	opts    types.BackendSpawnOpts
	adopt   func(ctx context.Context) error
	abandon func()
}

func (prepared *preparedTerminal) Program() []string               { return prepared.program }
func (prepared *preparedTerminal) Env() map[string]string          { return prepared.env }
func (prepared *preparedTerminal) Opts() types.BackendSpawnOpts    { return prepared.opts }
func (prepared *preparedTerminal) Adopt(ctx context.Context) error { return prepared.adopt(ctx) }
func (prepared *preparedTerminal) Abandon()                        { prepared.abandon() }

// PrepareTerminal opens a terminal agent's session on its harness's server: a fresh one, or the one
// sessionID names. What the terminal runs and needs comes back with it.
func PrepareTerminal(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, role types.TerminalAttachRole, opts types.BackendSpawnOpts, sessionID *string) (types.PreparedTerminal, error) {
	key, err := registry.HeldKeyOf(adapter, opts)
	if err != nil {
		return nil, err
	}
	// The terminal's own environment holds the server's credential; the agent's tools never get it.
	clientEnv := role.ClientEnv()
	env := map[string]string{}
	for name, value := range registry.HeldAgentEnv(opts) {
		if _, owned := clientEnv[name]; !owned {
			env[name] = value
		}
	}
	sessionCtx, err := sessionContext(state, key)
	if err != nil {
		return nil, err
	}
	cwd, err := registry.HeldCwd(opts)
	if err != nil {
		return nil, err
	}
	session, err := role.Attach(ctx, opts, env, sessionOpen(cwd, sessionID), sessionCtx)
	if err != nil {
		return nil, err
	}
	launched := opts
	launched.Env = mergeEnv(opts.Env, session.Env())
	return &preparedTerminal{
		program: session.Argv(),
		env:     session.Env(),
		opts:    launched,
		adopt: func(ctx context.Context) error {
			return adoptTerminal(ctx, state, adapter, key, session, launched)
		},
		abandon: session.Release,
	}, nil
}

// StartAttachedTerminal starts a terminal agent in a PTY orchd holds, its terminal program attached to its
// session on the harness's server: the one sessionID names, or a fresh one.
func StartAttachedTerminal(ctx context.Context, state *DaemonState, adapter types.AgentAdapter, role types.TerminalAttachRole, opts types.BackendSpawnOpts, sessionID *string, recording registry.HeldRecording) (backends.LaunchedAgent, error) {
	prepared, err := PrepareTerminal(ctx, state, adapter, role, opts, sessionID)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	program := prepared.Program()
	if len(program) == 0 {
		prepared.Abandon()
		return backends.LaunchedAgent{}, fmt.Errorf("harness %s gave an empty terminal program", adapter.Id)
	}
	launched, err := registry.StartHeldAgent(ctx, state.Records(), state.Held, adapter, prepared.Opts(), recording, &registry.HeldProgram{File: program[0], Args: program[1:]})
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
	return func(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (types.PreparedTerminal, error) {
		role := TerminalAttach(adapter)
		if role == nil || types.FormStdio(opts.Form) != types.StdioKindTerminal {
			return nil, nil
		}
		return PrepareTerminal(ctx, state, adapter, role, opts, nil)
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
