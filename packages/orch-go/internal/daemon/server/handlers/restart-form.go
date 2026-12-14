// Restart in a held form: an agent whose process orchd holds is relaunched on its recorded session,
// in its own form or in another. The agent keeps its id, its lease and its backend; only the
// process, the channel and, on a switch, the open `agent_forms` row change.
package handlers

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// formRole is what a form needs from its harness: a session driver on pipes; for a terminal, the
// session attach its terminal program joins, or else a resume argv.
type formRole struct {
	Stdio  types.StdioKind
	Driver types.HeldSessionDriver
	Attach types.TerminalAttachRole
	Role   types.ResumeRole
}

// existingAgent records a held process for an agent the store already holds, as every restart does.
const existingAgent registry.HeldRecording = "existing-agent"

// FormRestart is what a restart in a held form leaves to its caller.
type FormRestart struct {
	// AwaitBridge is true when the relaunched harness reports through a bridge or hooks, so the
	// restart is done once it has reported again.
	AwaitBridge bool
}

func formRoleOf(adapter types.AgentAdapter, form types.FormId) (*formRole, error) {
	switch types.FormStdio[form] {
	case types.StdioKindPipes:
		driver := server.SessionDriver(adapter, form)
		if driver == nil {
			return nil, nil
		}
		return &formRole{Stdio: types.StdioKindPipes, Driver: driver}, nil
	case types.StdioKindTerminal:
		if attach := server.TerminalAttach(adapter); attach != nil {
			return &formRole{Stdio: types.StdioKindTerminal, Attach: attach}, nil
		}
		if adapter.Resume == nil {
			return nil, nil
		}
		return &formRole{Stdio: types.StdioKindTerminal, Role: adapter.Resume}, nil
	case types.StdioKindNone:
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown stdio %s", types.FormStdio[form])
	}
}

// requireReopen refuses unless the form's driver can reopen a recorded session.
func requireReopen(ctx context.Context, state *server.DaemonState, view orchd.AgentView, adapter types.AgentAdapter, form types.FormId, driver types.HeldSessionDriver) error {
	settings, err := server.GlobalSettings(ctx, state)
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
	if err := server.EndSessionAgent(ctx, key); err != nil {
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
	key := string(agent.ID)
	_, err := presence.WhileSwappingProcess(ctx, dbOf(state), key, func() (struct{}, error) {
		if err := endHeldProcess(ctx, state, agent); err != nil {
			return struct{}{}, err
		}
		if _, err := Reclaim(ctx, dbOf(state), wire.ReclaimParams{Target: key}); err != nil {
			return struct{}{}, err
		}
		if err := start(); err != nil {
			return struct{}{}, err
		}
		if form != nil {
			if err := dbOf(state).SetForm(ctx, key, time.Now().UnixMilli(), *form); err != nil {
				return struct{}{}, err
			}
		}
		return struct{}{}, nil
	})
	return err
}

func viewOf(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (orchd.AgentView, error) {
	view, err := dbOf(state).AgentView(ctx, string(agent.ID))
	if err != nil {
		return orchd.AgentView{}, err
	}
	if view == nil {
		return orchd.AgentView{}, fmt.Errorf("unknown agent: %s", agent.ID)
	}
	return *view, nil
}

func recordedSessionID(ctx context.Context, state *server.DaemonState, agentID string) (*string, error) {
	status, err := dbOf(state).SelectAgentStatus(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if status == nil {
		return nil, nil
	}
	return status.SessionId, nil
}

func prepareFormRestart(ctx context.Context, state *server.DaemonState, agent types.HereAgent, view orchd.AgentView, adapter types.AgentAdapter, form types.FormId) (types.LaunchPolicy, types.BackendSpawnOpts, error) {
	relaunch, err := launch.PrepareRelaunch(ctx, state, view, adapter, view.Tuning.Model)
	if err != nil {
		return types.LaunchPolicy{}, types.BackendSpawnOpts{}, err
	}
	opts, err := launch.RestartOpts(ctx, state, agent, view, relaunch, view.Tuning, orchd.FormId(form))
	return relaunch, opts, err
}

// RestartPipes starts an agent that runs on pipes again, on its recorded session when it has one.
func RestartPipes(ctx context.Context, state *server.DaemonState, agent types.HereAgent, adapter types.AgentAdapter) (FormRestart, error) {
	view, err := viewOf(ctx, state, agent)
	if err != nil {
		return FormRestart{}, err
	}
	if view.Form == nil {
		return FormRestart{}, fmt.Errorf("%s records no form to restart in", view.Name)
	}
	_, opts, err := prepareFormRestart(ctx, state, agent, view, adapter, types.FormId(*view.Form))
	if err != nil {
		return FormRestart{}, err
	}
	sessionID, err := recordedSessionID(ctx, state, string(agent.ID))
	if err != nil {
		return FormRestart{}, err
	}
	if sessionID != nil {
		viewForm := types.FormId(*view.Form)
		role, err := formRoleOf(adapter, viewForm)
		if err != nil {
			return FormRestart{}, err
		}
		if role != nil && role.Stdio == types.StdioKindPipes {
			if err := requireReopen(ctx, state, view, adapter, viewForm, role.Driver); err != nil {
				return FormRestart{}, err
			}
		}
	}
	err = swapProcess(ctx, state, agent, nil, func() error {
		_, err := server.StartSessionAgent(ctx, state, adapter, opts, sessionID, existingAgent)
		return err
	})
	if err != nil {
		return FormRestart{}, err
	}
	return FormRestart{AwaitBridge: false}, nil
}

// switchPlan is the session and role a switch to a form rests on.
type switchPlan struct {
	target    formRole
	sessionID string
}

// planSwitch is the session and role a switch to `form` rests on, or the first refusal. Nothing of
// the running agent is ended here.
func planSwitch(ctx context.Context, state *server.DaemonState, view orchd.AgentView, adapter types.AgentAdapter, form types.FormId) (switchPlan, error) {
	target, err := formRoleOf(adapter, form)
	if err != nil {
		return switchPlan{}, err
	}
	if target == nil {
		return switchPlan{}, fmt.Errorf("harness %s has no %s form", adapter.Id, form)
	}
	var backendID *string
	if view.Environment.Plexer != nil {
		backendID = view.Environment.Plexer
	}
	var offers []types.StdioKind
	if backendID != nil {
		if backend, ok := registry.GetBackend(types.BackendId(*backendID)); ok {
			if offering, ok := backend.Unwrap().(interface{ Offers() []types.StdioKind }); ok {
				offers = offering.Offers()
			}
		}
	}
	if offers == nil || !types.OffersForm(offers, form) {
		named := "none"
		if backendID != nil {
			named = *backendID
		}
		return switchPlan{}, fmt.Errorf("cannot switch %s to %s: its backend %s does not run that form", view.Name, form, named)
	}
	sessionID, err := recordedSessionID(ctx, state, view.Id)
	if err != nil {
		return switchPlan{}, err
	}
	if sessionID == nil {
		return switchPlan{}, fmt.Errorf("cannot switch %s to %s: no session id is recorded", view.Name, form)
	}
	// The orchd-held side of the switch says whether the harness's terminal program reads its
	// sessions.
	var held types.HeldSessionDriver
	if target.Stdio == types.StdioKindPipes {
		held = target.Driver
	} else if view.Form != nil {
		held = server.SessionDriver(adapter, types.FormId(*view.Form))
	}
	if held == nil || !held.SharesSessions() {
		return switchPlan{}, fmt.Errorf("cannot switch %s to %s: the %s binding does not share sessions with its TUI", view.Name, form, adapter.Id)
	}
	if target.Stdio == types.StdioKindPipes {
		if err := requireReopen(ctx, state, view, adapter, form, target.Driver); err != nil {
			return switchPlan{}, err
		}
	}
	return switchPlan{target: *target, sessionID: *sessionID}, nil
}

func prepareSwitch(ctx context.Context, state *server.DaemonState, agent types.HereAgent, adapter types.AgentAdapter, form types.FormId) (orchd.AgentView, types.BackendSpawnOpts, switchPlan, error) {
	view, err := viewOf(ctx, state, agent)
	if err != nil {
		return orchd.AgentView{}, types.BackendSpawnOpts{}, switchPlan{}, err
	}
	_, opts, err := prepareFormRestart(ctx, state, agent, view, adapter, form)
	if err != nil {
		return orchd.AgentView{}, types.BackendSpawnOpts{}, switchPlan{}, err
	}
	plan, err := planSwitch(ctx, state, view, adapter, form)
	return view, opts, plan, err
}

// SwitchForm relaunches an agent in another form, on its recorded session.
func SwitchForm(ctx context.Context, state *server.DaemonState, agent types.HereAgent, adapter types.AgentAdapter, form types.FormId) (FormRestart, error) {
	_, opts, plan, err := prepareSwitch(ctx, state, agent, adapter, form)
	if err != nil {
		return FormRestart{}, err
	}
	target, sessionID := plan.target, plan.sessionID
	switch target.Stdio {
	case types.StdioKindPipes:
		err := swapProcess(ctx, state, agent, &form, func() error {
			_, err := server.StartSessionAgent(ctx, state, adapter, opts, &sessionID, existingAgent)
			return err
		})
		if err != nil {
			return FormRestart{}, err
		}
		return FormRestart{AwaitBridge: false}, nil
	case types.StdioKindTerminal:
		if target.Attach != nil {
			attach := target.Attach
			err := swapProcess(ctx, state, agent, &form, func() error {
				_, err := server.StartAttachedTerminal(ctx, state, adapter, attach, opts, &sessionID, existingAgent)
				return err
			})
			if err != nil {
				return FormRestart{}, err
			}
			return FormRestart{AwaitBridge: false}, nil
		}
		argv, err := target.Role.Argv(opts.SpawnOpts(), sessionID)
		if err != nil {
			return FormRestart{}, err
		}
		if len(argv) == 0 {
			return FormRestart{}, fmt.Errorf("harness %s gave an empty resume command", adapter.Id)
		}
		program := registry.HeldProgram{File: argv[0], Args: argv[1:]}
		err = swapProcess(ctx, state, agent, &form, func() error {
			_, err := registry.StartHeldAgent(ctx, state.Records(), state.Held, adapter, opts, existingAgent, &program)
			return err
		})
		if err != nil {
			return FormRestart{}, err
		}
		extension, err := dbOf(state).AgentExtension(ctx, string(agent.ID), adapter)
		if err != nil {
			return FormRestart{}, err
		}
		return FormRestart{AwaitBridge: extension.Bridge != nil || extension.Hooks != nil}, nil
	default:
		return FormRestart{}, errors.New("unknown form role " + string(target.Stdio))
	}
}
