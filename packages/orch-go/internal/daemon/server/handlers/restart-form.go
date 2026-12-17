// Restart in a held form: an agent whose process orchd holds is relaunched on its recorded session,
// in its own form or in another. The agent keeps its id, its lease and its backend; only the
// process, the channel and, on a switch, the open `agent_forms` row change.
package handlers

import (
	"context"
	"fmt"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// formRole is what a form needs from its harness: a session driver on pipes; for a terminal, the
// session attach its terminal program joins, or else a resume argv.
type formStdio string

const (
	formStdioPipes    formStdio = "pipes"
	formStdioTerminal formStdio = "terminal"
)

type formRole struct {
	Stdio  formStdio
	Driver types.HeldSessionDriver
	Attach *types.TerminalAttachRole
	Role   types.ResumeRole
}

// existingAgent records a held process for an agent the store already holds, as every restart does.
const existingAgent held.HeldRecording = "existing-agent"

// formRestart is what a restart in a held form leaves to its caller.
type formRestart struct {
	// AwaitBridge is true when the relaunched harness reports through a bridge or hooks, so the
	// restart is done once it has reported again.
	AwaitBridge bool
}

func formRoleOf(adapter types.AgentAdapter, form types.FormId, environ func() []string) (*formRole, error) {
	switch types.FormStdio(form) {
	case types.StdioKindPipes:
		driver := server.SessionDriver(adapter, form, environ)
		if driver == nil {
			return nil, nil
		}
		return &formRole{Stdio: formStdioPipes, Driver: driver}, nil
	case types.StdioKindTerminal:
		if attach := server.TerminalAttach(adapter); attach != nil {
			return &formRole{Stdio: formStdioTerminal, Attach: attach}, nil
		}
		if adapter.Resume == nil {
			return nil, nil
		}
		return &formRole{Stdio: formStdioTerminal, Role: adapter.Resume}, nil
	case types.StdioKindNone:
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown stdio %s", types.FormStdio(form))
	}
}

// requireReopen refuses unless the form's driver can reopen a recorded session.
func requireReopen(ctx context.Context, state *server.DaemonState, view orchd.AgentView, adapter types.AgentAdapter, form types.FormId, driver types.HeldSessionDriver) error {
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return err
	}
	reopens, err := driver.Reopens(ctx, state.Pipes, settings)
	if err != nil {
		return err
	}
	if !reopens {
		return fmt.Errorf("cannot switch %s to %s: the %s binding does not offer session load", view.Name, form, adapter.Id)
	}
	return nil
}

// endHeldProcess ends the agent's process and its channel, and waits until orchd holds nothing
// under its key.
func endHeldProcess(ctx context.Context, state *server.DaemonState, agent types.HereAgent) error {
	key := string(agent.ID)
	if err := state.Sessions.End(ctx, key); err != nil {
		return err
	}
	var terminal types.HeldTerminal = types.AgentHeldTerminal{Agent: agent}
	if state.Held.Has(terminal) {
		ended := make(chan struct{})
		var endedOnce sync.Once
		unsubscribe, err := state.Held.Subscribe(terminal, func(string) {}, func(types.PtyExit) { endedOnce.Do(func() { close(ended) }) })
		if err != nil {
			return err
		}
		defer unsubscribe()
		if err := state.Held.Kill(key); err != nil {
			return err
		}
		select {
		case <-ended:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// swapProcess swaps the agent's held process for the one `start` runs. The old claim goes first,
// since the relaunched harness claims the row afresh; a switch opens the next form row before it
// starts.
func swapProcess(ctx context.Context, state *server.DaemonState, agent types.HereAgent, form *types.FormId, start func() error) error {
	key := agent.ID
	return state.Presence.WhileSwappingProcess(ctx, key, func() error {
		if err := endHeldProcess(ctx, state, agent); err != nil {
			return err
		}
		if err := reclaimAgent(ctx, state, string(key), nil); err != nil {
			return err
		}
		if err := start(); err != nil {
			return err
		}
		if form != nil {
			return dbOf(state).SetForm(ctx, key, state.Clock().UnixMilli(), *form)
		}
		return nil
	})
}

func viewOf(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (orchd.AgentView, error) {
	view, err := dbOf(state).AgentView(ctx, agent.ID)
	if err != nil {
		return orchd.AgentView{}, err
	}
	if view == nil {
		return orchd.AgentView{}, fmt.Errorf("unknown agent: %s", agent.ID)
	}
	return *view, nil
}

func recordedSessionID(ctx context.Context, state *server.DaemonState, agentID types.AgentId) (orchd.Optional[string], error) {
	status, err := dbOf(state).SelectAgentStatus(ctx, agentID)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	if status == nil {
		return orchd.Optional[string]{}, nil
	}
	return status.SessionId, nil
}

func prepareFormRestart(ctx context.Context, state *server.DaemonState, agent types.HereAgent, view orchd.AgentView, adapter types.AgentAdapter, form types.FormId) (types.BackendSpawnOpts, error) {
	relaunch, err := launch.PrepareRelaunch(ctx, state, view, adapter, view.Tuning.Model)
	if err != nil {
		return types.BackendSpawnOpts{}, err
	}
	opts, err := launch.RestartOpts(ctx, state, agent, view, relaunch, policy.PinnedTuning(view), orchd.FormId(form))
	return opts, err
}

// restartPipes starts an agent that runs on pipes again, on its recorded session when it has one.
func restartPipes(ctx context.Context, state *server.DaemonState, agent types.HereAgent, adapter types.AgentAdapter) (formRestart, error) {
	view, err := viewOf(ctx, state, agent)
	if err != nil {
		return formRestart{}, err
	}
	if !view.Form.Set {
		return formRestart{}, fmt.Errorf("%s records no form to restart in", view.Name)
	}
	opts, err := prepareFormRestart(ctx, state, agent, view, adapter, types.FormId(view.Form.Value))
	if err != nil {
		return formRestart{}, err
	}
	sessionID, err := recordedSessionID(ctx, state, agent.ID)
	if err != nil {
		return formRestart{}, err
	}
	if sessionID.Set {
		viewForm := types.FormId(view.Form.Value)
		role, err := formRoleOf(adapter, viewForm, state.Environ)
		if err != nil {
			return formRestart{}, err
		}
		if role != nil && role.Stdio == formStdioPipes {
			if err := requireReopen(ctx, state, view, adapter, viewForm, role.Driver); err != nil {
				return formRestart{}, err
			}
		}
	}
	err = swapProcess(ctx, state, agent, nil, func() error {
		_, err := server.StartSessionAgent(ctx, state, adapter, opts, sessionID, existingAgent)
		return err
	})
	if err != nil {
		return formRestart{}, err
	}
	return formRestart{AwaitBridge: false}, nil
}

// switchPlan is the session and role a switch to a form rests on.
type switchPlan struct {
	target    formRole
	sessionID types.SessionId
}

// planSwitch is the session and role a switch to `form` rests on, or the first refusal. Nothing of
// the running agent is ended here.
func planSwitch(ctx context.Context, state *server.DaemonState, view orchd.AgentView, adapter types.AgentAdapter, form types.FormId) (switchPlan, error) {
	target, err := formRoleOf(adapter, form, state.Environ)
	if err != nil {
		return switchPlan{}, err
	}
	if target == nil {
		return switchPlan{}, fmt.Errorf("harness %s has no %s form", adapter.Id, form)
	}
	if err := requireBackendForm(state, view, form); err != nil {
		return switchPlan{}, err
	}
	sessionID, err := recordedSessionID(ctx, state, types.AgentId(view.Id))
	if err != nil {
		return switchPlan{}, err
	}
	if !sessionID.Set {
		return switchPlan{}, fmt.Errorf("cannot switch %s to %s: no session id is recorded", view.Name, form)
	}
	if err := requireSharedSessions(view, adapter, form, *target, state.Environ); err != nil {
		return switchPlan{}, err
	}
	if target.Stdio == formStdioPipes {
		if err := requireReopen(ctx, state, view, adapter, form, target.Driver); err != nil {
			return switchPlan{}, err
		}
	}
	return switchPlan{target: *target, sessionID: types.SessionId(sessionID.Value)}, nil
}

// requireBackendForm refuses a switch to a form the agent's backend does not run.
func requireBackendForm(state *server.DaemonState, view orchd.AgentView, form types.FormId) error {
	var backendID orchd.Optional[string]
	if view.Environment.Plexer.Set {
		backendID = view.Environment.Plexer
	}
	var offers []types.StdioKind
	if backendID.Set {
		if backend, ok := state.Backends.GetBackend(types.BackendId(backendID.Value)); ok {
			offers = backend.Offers()
		}
	}
	if offers != nil && types.OffersForm(offers, form) {
		return nil
	}
	named := "none"
	if backendID.Set {
		named = backendID.Value
	}
	return fmt.Errorf("cannot switch %s to %s: its backend %s does not run that form", view.Name, form, named)
}

// requireSharedSessions refuses a switch whose orchd-held side does not share sessions with the
// harness's terminal program.
func requireSharedSessions(view orchd.AgentView, adapter types.AgentAdapter, form types.FormId, target formRole, environ func() []string) error {
	var held types.HeldSessionDriver
	if target.Stdio == formStdioPipes {
		held = target.Driver
	} else if view.Form.Set {
		held = server.SessionDriver(adapter, types.FormId(view.Form.Value), environ)
	}
	if held == nil || !held.SharesSessions() {
		return fmt.Errorf("cannot switch %s to %s: the %s binding does not share sessions with its TUI", view.Name, form, adapter.Id)
	}
	return nil
}

func prepareSwitch(ctx context.Context, state *server.DaemonState, agent types.HereAgent, adapter types.AgentAdapter, form types.FormId) (orchd.AgentView, types.BackendSpawnOpts, switchPlan, error) {
	view, err := viewOf(ctx, state, agent)
	if err != nil {
		return orchd.AgentView{}, types.BackendSpawnOpts{}, switchPlan{}, err
	}
	opts, err := prepareFormRestart(ctx, state, agent, view, adapter, form)
	if err != nil {
		return orchd.AgentView{}, types.BackendSpawnOpts{}, switchPlan{}, err
	}
	plan, err := planSwitch(ctx, state, view, adapter, form)
	return view, opts, plan, err
}

// switchForm relaunches an agent in another form, on its recorded session.
func switchForm(ctx context.Context, state *server.DaemonState, agent types.HereAgent, adapter types.AgentAdapter, form types.FormId) (formRestart, error) {
	_, opts, plan, err := prepareSwitch(ctx, state, agent, adapter, form)
	if err != nil {
		return formRestart{}, err
	}
	target, sessionID := plan.target, plan.sessionID
	var restarted formRestart
	switch target.Stdio {
	case formStdioPipes:
		err := swapProcess(ctx, state, agent, &form, func() error {
			_, err := server.StartSessionAgent(ctx, state, adapter, opts, orchd.Some(string(sessionID)), existingAgent)
			return err
		})
		if err != nil {
			return formRestart{}, err
		}
		restarted = formRestart{AwaitBridge: false}
	case formStdioTerminal:
		if target.Attach != nil {
			attach := target.Attach
			err := swapProcess(ctx, state, agent, &form, func() error {
				_, err := server.StartAttachedTerminal(ctx, state, adapter, attach, opts, orchd.Some(string(sessionID)), existingAgent)
				return err
			})
			if err != nil {
				return formRestart{}, err
			}
			restarted = formRestart{AwaitBridge: false}
		} else {
			argv, err := target.Role.Argv(opts.SpawnOpts(), sessionID)
			if err != nil {
				return formRestart{}, err
			}
			if len(argv) == 0 {
				return formRestart{}, fmt.Errorf("harness %s gave an empty resume command", adapter.Id)
			}
			program := held.HeldProgram{File: argv[0], Args: argv[1:]}
			err = swapProcess(ctx, state, agent, &form, func() error {
				_, err := held.StartHeldAgent(ctx, state.Here, state.Records(), state.Held, adapter, opts, existingAgent, &program, state.Environ, state.Clock)
				return err
			})
			if err != nil {
				return formRestart{}, err
			}
			extension, err := dbOf(state).AgentExtension(ctx, agent.ID, adapter)
			if err != nil {
				return formRestart{}, err
			}
			restarted = formRestart{AwaitBridge: extension.Bridge != nil || extension.Hooks != nil}
		}
	}
	return restarted, nil
}
