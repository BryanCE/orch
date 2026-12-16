// Reload and restart: the harness relaunched in place, where the agent runs. This orchd does it
// for its own agents through their plexer and records the relaunch; an agent on a linked host is
// that host's orchd's to reload or restart, with its own settings and code.
package handlers

import (
	"context"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"math"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// readyWait is how long a relaunched bridge gets to report.
func readyWait(state *server.DaemonState) (time.Duration, error) {
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return 0, err
	}
	return time.Duration(settings.Timeouts.ResetReadyMS) * time.Millisecond, nil
}

// readySeconds is how long a relaunched bridge gets to report, in whole seconds.
func readySeconds(state *server.DaemonState) (int64, error) {
	wait, err := readyWait(state)
	if err != nil {
		return 0, err
	}
	return int64(math.Round(wait.Seconds())), nil
}

// bridgeLive reports whether the agent's bridge reports while its process is live, from a report
// newer than `wasUpdatedAt`.
func bridgeLive(ctx context.Context, state *server.DaemonState, agent types.HereAgent, wasUpdatedAt *float64) (bool, error) {
	db := state.Store.Get()
	status, err := db.SelectAgentStatus(ctx, string(agent.ID))
	if err != nil {
		return false, err
	}
	if status == nil {
		return false, nil
	}
	live, err := state.Liveness.HereIsLive(ctx, agent)
	if err != nil {
		return false, err
	}
	return live && (wasUpdatedAt == nil || status.UpdatedAt > *wasUpdatedAt), nil
}

// outcomeOf is a lifecycle outcome with the form the agent runs in now.
func outcomeOf(ctx context.Context, state *server.DaemonState, agent types.HereAgent, fields orchd.LifecycleOutcome) (*orchd.LifecycleOutcome, error) {
	view, err := state.Store.Get().AgentView(ctx, string(agent.ID))
	if err != nil {
		return nil, err
	}
	fields.Form = orchd.Optional[orchd.FormId]{}
	if view != nil {
		fields.Form = view.Form
	}
	return &fields, nil
}

// awaitBridge waits for the agent's bridge to report again, until the ready wait passes. The bridge
// attaching is a status write, which resumes the wait.
func awaitBridge(ctx context.Context, state *server.DaemonState, agent types.HereAgent, wasUpdatedAt *float64) (bool, error) {
	wait, err := readyWait(state)
	if err != nil {
		return false, err
	}
	return state.Waits.Status.SettledWithin(ctx, []string{string(agent.ID)}, wait, func() (bool, error) {
		return bridgeLive(ctx, state, agent, wasUpdatedAt)
	})
}

// verbAndAwaitBridge applies a lifecycle verb through the agent's one lifecycle mechanism, and
// answers once its bridge reports again.
func verbAndAwaitBridge(ctx context.Context, state *server.DaemonState, agent types.HereAgent, verb types.LifecycleVerb, command orchd.Optional[string]) (*orchd.LifecycleOutcome, error) {
	db := state.Store.Get()
	status, err := db.SelectAgentStatus(ctx, string(agent.ID))
	if err != nil {
		return nil, err
	}
	var wasUpdatedAt *float64
	if status != nil {
		wasUpdatedAt = &status.UpdatedAt
	}
	pane, err := server.InputPaneOf(ctx, state, agent)
	if err != nil {
		return nil, err
	}
	applied := func() error {
		if pane != nil {
			if err := server.ClearPrompt(ctx, state, *pane); err != nil {
				return err
			}
		}
		err := applyVerb(ctx, state, agent, verb)
		return err
	}()
	if applied != nil {
		reason := applied.Error()
		return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: false, Reason: orchd.Some(reason), Command: command})
	}
	return awaitBridgeOutcome(ctx, state, agent, wasUpdatedAt, command, nil, func(seconds int64) string {
		return fmt.Sprintf("bridge status did not refresh within %ds after %s", seconds, verb)
	})
}

// awaitBridgeOutcome answers once the agent's bridge reports again, or once the ready wait passes.
// The answer names the relaunch when there is one. On a timeout it takes its reason from timedOut,
// given the ready wait in whole seconds.
func awaitBridgeOutcome(ctx context.Context, state *server.DaemonState, agent types.HereAgent, wasUpdatedAt *float64, command orchd.Optional[string], relaunch *orchd.Relaunch, timedOut func(seconds int64) string) (*orchd.LifecycleOutcome, error) {
	seconds, err := readySeconds(state)
	if err != nil {
		return nil, err
	}
	ready, err := awaitBridge(ctx, state, agent, wasUpdatedAt)
	if err != nil {
		return nil, err
	}
	if ready {
		return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: true, Command: command, Relaunched: relaunch, Bridge: true})
	}
	reason := timedOut(seconds)
	return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: false, Reason: orchd.Some(reason), Command: command, Relaunched: relaunch})
}

// recordedAdapter is the recorded harness of an agent this orchd runs.
func recordedAdapter(ctx context.Context, state *server.DaemonState, key string, verb types.LifecycleVerb) (types.AgentAdapter, error) {
	view, err := state.Store.Get().AgentView(ctx, key)
	if err != nil {
		return types.AgentAdapter{}, err
	}
	var adapter *types.AgentAdapter
	if view != nil && view.HarnessId != "" {
		found, ok := adapters.GetAdapter(types.AdapterId(view.HarnessId), state.PackageRoot(), state.Presence)
		if ok {
			adapter = found
		}
	}
	if adapter == nil {
		return types.AgentAdapter{}, fmt.Errorf("%s has no recorded harness - cannot determine its %s mechanism", key, verb)
	}
	return *adapter, nil
}

// recordedHarness is the recorded harness of an agent this orchd runs, and its text for `verb`.
func recordedHarness(ctx context.Context, state *server.DaemonState, key string, verb types.LifecycleVerb) (types.AgentAdapter, string, error) {
	adapter, err := recordedAdapter(ctx, state, key, verb)
	if err != nil {
		return types.AgentAdapter{}, "", err
	}
	if adapter.LifecycleControl == nil {
		return types.AgentAdapter{}, "", fmt.Errorf("adapter %s has no %s mechanism", adapter.Id, verb)
	}
	command := adapter.LifecycleControl.LifecycleCmd(verb)
	if command == nil || command.Text == "" {
		return types.AgentAdapter{}, "", fmt.Errorf("adapter %s has no %s mechanism", adapter.Id, verb)
	}
	return adapter, command.Text, nil
}

// reloadHere reloads an agent this orchd runs: stale shims for its harness redeploy first, since
// a reload exists to pick up new code.
func reloadHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (*orchd.LifecycleOutcome, error) {
	adapter, _, err := recordedHarness(ctx, state, string(agent.ID), types.LifecycleVerbReload)
	if err != nil {
		return nil, err
	}
	if err := launch.RefreshShim(ctx, state, adapter); err != nil {
		return nil, err
	}
	return verbAndAwaitBridge(ctx, state, agent, types.LifecycleVerbReload, orchd.Optional[string]{})
}

// relaunchPlan is the launch a restart runs and the relaunch it records: the harness, extension
// and tuning it moves onto.
type relaunchPlan struct {
	adapter  types.AgentAdapter
	launch   types.LaunchPolicy
	relaunch orchd.Relaunch
}

// relaunchTarget plans the launch a restart runs and the relaunch it records. Nothing is
// written, so a refusal here leaves the agent as it is.
func relaunchTarget(ctx context.Context, state *server.DaemonState, view orchd.AgentView, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) (relaunchPlan, error) {
	settings, err := server.AgentSettings(ctx, state, view.Id)
	if err != nil {
		return relaunchPlan{}, err
	}
	var switched *types.AgentAdapter
	if request.Harness.Set {
		named, err := admission.ResolveAdapterOrDie(request.Harness.Value, state.PackageRoot(), state.Presence)
		if err != nil {
			return relaunchPlan{}, err
		}
		if named.Id != recorded.Id {
			switched = &named
		}
	}
	adapter := recorded
	if switched != nil {
		adapter = *switched
	}
	flags := types.AgentFlags{ModelFlag: request.Model, ThinkingFlag: request.Thinking}
	var pinned *policy.AgentTuning
	if switched == nil {
		recorded := policy.PinnedTuning(view)
		pinned = &recorded
	}
	tuning, err := session.ResolveTuningOrDie(flags, settings, adapter.Id, pinned)
	if err != nil {
		return relaunchPlan{}, err
	}
	model, err := admission.AdmitLaunchModel(settings, adapter.Id, state.Services.Models, tuning.Model, state.PackageRoot(), state.Presence)
	if err != nil {
		return relaunchPlan{}, err
	}
	prepared, err := launch.PrepareRelaunch(ctx, state, view, adapter, orchd.Some(model))
	if err != nil {
		return relaunchPlan{}, err
	}
	return relaunchPlan{
		adapter: adapter,
		launch:  prepared,
		relaunch: orchd.Relaunch{
			HarnessId: string(adapter.Id),
			Extension: prepared.Extension,
			Model:     model,
			Thinking:  tuning.Thinking,
		},
	}, nil
}

// relaunchTuning is the tuning a relaunch moves the agent onto.
func relaunchTuning(relaunch orchd.Relaunch) policy.AgentTuning {
	model := relaunch.Model
	thinking := string(relaunch.Thinking)
	return policy.AgentTuning{Model: orchd.Some(model), Thinking: orchd.Some(thinking)}
}

// plannedRelaunch is the target launch and its command, prepared before ending the running agent.
type plannedRelaunch struct {
	relaunchPlan
	view    orchd.AgentView
	argv    []string
	command string
}

// planRelaunch prepares the target launch and its command before ending the running agent.
func planRelaunch(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) (plannedRelaunch, error) {
	view, err := state.Store.Get().AgentView(ctx, string(agent.ID))
	if err != nil {
		return plannedRelaunch{}, err
	}
	if view == nil {
		return plannedRelaunch{}, fmt.Errorf("unknown agent: %s", string(agent.ID))
	}
	plan, err := relaunchTarget(ctx, state, *view, recorded, request)
	if err != nil {
		return plannedRelaunch{}, err
	}
	thinking := types.ThinkingLevel(plan.relaunch.Thinking)
	argv, err := admission.LaunchArgv(plan.adapter, plan.launch, admission.LaunchTuning{Model: orchd.Some(plan.relaunch.Model), Thinking: orchd.Some(thinking)}, state.Directory)
	if err != nil {
		return plannedRelaunch{}, err
	}
	return plannedRelaunch{relaunchPlan: plan, view: *view, argv: argv, command: session.ShellCommand(types.ShellDialectPosix, argv)}, nil
}

// preTrust trusts the planned harness's workspace before it starts there, when it needs that.
func preTrust(ctx context.Context, state *server.DaemonState, agent types.HereAgent, adapter types.AgentAdapter) error {
	location, err := state.Store.Get().AgentLocation(ctx, string(agent.ID))
	if err != nil {
		return err
	}
	if location != nil && adapter.WorkspaceTrust != nil {
		return adapter.WorkspaceTrust.PreTrustWorkspace(location.Cwd)
	}
	return nil
}

// awaitRelaunchedBridge answers a restart once the relaunched harness's bridge reports, from a
// report newer than `wasUpdatedAt`; the store has moved the agent onto `relaunch` either way. A
// restart in a form passes nil for both command and relaunch.
func awaitRelaunchedBridge(ctx context.Context, state *server.DaemonState, agent types.HereAgent, wasUpdatedAt *float64, command orchd.Optional[string], relaunch *orchd.Relaunch) (*orchd.LifecycleOutcome, error) {
	return awaitBridgeOutcome(ctx, state, agent, wasUpdatedAt, command, relaunch, func(seconds int64) string {
		state.Services.Logger.ForAgent(string(agent.ID)).Warn("lifecycle.restart-bridge-timeout")
		return fmt.Sprintf("relaunched but bridge status did not refresh within %ds", seconds)
	})
}

// statusUpdatedAt is when the agent's status was last written, or nil when it has none.
func statusUpdatedAt(ctx context.Context, db *store.Store, agentID types.AgentId) (*float64, error) {
	status, err := db.SelectAgentStatus(ctx, string(agentID))
	if err != nil || status == nil {
		return nil, err
	}
	return &status.UpdatedAt, nil
}

func planPlacedRelaunch(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) (plannedRelaunch, types.BackendSpawnOpts, error) {
	planned, err := planRelaunch(ctx, state, agent, recorded, request)
	if err != nil {
		return plannedRelaunch{}, types.BackendSpawnOpts{}, err
	}
	opts, err := restartOptsForPlan(ctx, state, agent, planned)
	return planned, opts, err
}

func restartOptsForPlan(ctx context.Context, state *server.DaemonState, agent types.HereAgent, planned plannedRelaunch) (types.BackendSpawnOpts, error) {
	if !planned.view.Form.Set {
		return types.BackendSpawnOpts{}, fmt.Errorf("%s records no form to relaunch in", planned.view.Name)
	}
	if err := preTrust(ctx, state, agent, planned.adapter); err != nil {
		return types.BackendSpawnOpts{}, err
	}
	return launch.RestartOpts(ctx, state, agent, planned.view, planned.launch, relaunchTuning(planned.relaunch), planned.view.Form.Value)
}

// relaunchInPlace restarts an agent whose place is its harness's own program: the environment
// ends it and runs the planned harness in a fresh place for the same agent, whose process and
// handle the store then records. The relaunched harness claims the row afresh, so the old claim
// goes first.
func relaunchInPlace(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart, role types.RelaunchRole[types.PlacedHandle], handle types.PlacedHandle) (*orchd.LifecycleOutcome, error) {
	db := state.Store.Get()
	key := string(agent.ID)
	planned, opts, err := planPlacedRelaunch(ctx, state, agent, recorded, request)
	if err != nil {
		return nil, err
	}
	wasUpdatedAt, err := statusUpdatedAt(ctx, db, agent.ID)
	if err != nil {
		return nil, err
	}
	if err := reclaimAgent(ctx, state, key, &planned.relaunch); err != nil {
		return nil, err
	}
	if err := server.RelaunchPlace(ctx, state, agent, server.RelaunchTarget{Role: role, Handle: handle}, planned.argv, opts); err != nil {
		reason := fmt.Sprintf("relaunch failed: %s", err)
		return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: false, Reason: orchd.Some(reason), Command: orchd.Some(planned.command), Relaunched: &planned.relaunch})
	}
	return awaitRelaunchedBridge(ctx, state, agent, wasUpdatedAt, orchd.Some(planned.command), &planned.relaunch)
}

// restartAttached restarts a terminal agent whose terminal program attaches to its session on a
// server orchd holds: orchd lets the session go, relaunches the terminal program on the recorded
// session, or a fresh one when none is recorded, and drives it again. Nil for any other agent, and
// for a restart onto another harness, which relaunches the plain way.
func restartAttached(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) (*orchd.LifecycleOutcome, error) {
	db := state.Store.Get()
	key := string(agent.ID)
	role := server.TerminalAttach(recorded)
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return nil, err
	}
	if role == nil || !attachesInTerminal(view, recorded, request) {
		return nil, nil
	}
	form := view.Form
	_, quitText, err := recordedHarness(ctx, state, key, types.LifecycleVerbRestart)
	if err != nil {
		return nil, err
	}
	// Built before the running session ends, so a refusal leaves the agent running.
	plan, err := relaunchTarget(ctx, state, *view, recorded, request)
	if err != nil {
		return nil, err
	}
	opts, err := launch.RestartOpts(ctx, state, agent, *view, plan.launch, relaunchTuning(plan.relaunch), form.Value)
	if err != nil {
		return nil, err
	}
	prepared, err := reopenSession(ctx, state, agent, recorded, role, opts)
	if err != nil {
		return nil, err
	}
	command := session.ShellCommand(types.ShellDialectPosix, prepared.Program)
	if err := reclaimAgent(ctx, state, key, &plan.relaunch); err != nil {
		return nil, err
	}
	if err := server.RelaunchTerminal(ctx, state, agent, quitText, prepared.Program, prepared.Opts); err != nil {
		prepared.Abandon()
		reason := fmt.Sprintf("relaunch failed: %s", err)
		return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: false, Reason: orchd.Some(reason), Command: orchd.Some(command), Relaunched: &plan.relaunch})
	}
	if err := prepared.Adopt(ctx); err != nil {
		return nil, err
	}
	return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: true, Command: orchd.Some(command), Relaunched: &plan.relaunch, Bridge: true})
}

// reopenSession lets the agent's held session go and prepares its terminal program on the recorded
// session, or a fresh one when none is recorded.
func reopenSession(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, role *types.TerminalAttachRole, opts types.BackendSpawnOpts) (*types.PreparedTerminal, error) {
	sessionID, err := recordedSessionID(ctx, state, agent.ID)
	if err != nil {
		return nil, err
	}
	if err := state.Sessions.End(ctx, string(agent.ID)); err != nil {
		return nil, err
	}
	return server.PrepareTerminal(ctx, state, recorded, role, opts, sessionID)
}

// attachesInTerminal reports whether an agent runs in a terminal form and the restart keeps its harness.
func attachesInTerminal(view *orchd.AgentView, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) bool {
	if view == nil || !view.Form.Set || types.FormStdio(types.FormId(view.Form.Value)) != types.StdioKindTerminal {
		return false
	}
	return !request.Harness.Set || types.AdapterId(request.Harness.Value) == recorded.Id
}

// restartInForm restarts an agent whose process orchd holds in a form: in `request.form` when
// that is another form, else in the form it has when that one needs pipes. Nil when neither
// applies. A harness that reports through a bridge is done once it reports again.
func restartInForm(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) (*orchd.LifecycleOutcome, error) {
	db := state.Store.Get()
	view, err := db.AgentView(ctx, string(agent.ID))
	if err != nil {
		return nil, err
	}
	switching, applies := formRestartOf(view, request)
	if !applies {
		return nil, nil
	}
	if request.Harness.Set || request.Model.Set || request.Thinking.Set {
		return nil, fmt.Errorf("cannot restart %s in a form and on another harness or model at once", string(agent.ID))
	}
	wasUpdatedAt, err := statusUpdatedAt(ctx, db, agent.ID)
	if err != nil {
		return nil, err
	}
	restart, err := runFormRestart(ctx, state, agent, recorded, request, switching)
	if err != nil {
		return nil, err
	}
	if !restart.AwaitBridge {
		return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: true})
	}
	return awaitRelaunchedBridge(ctx, state, agent, wasUpdatedAt, orchd.Optional[string]{}, nil)
}

// formRestartOf reports whether a restart switches the agent to another form, and whether a form
// restart applies at all: a switch, or an agent whose form needs pipes.
func formRestartOf(view *orchd.AgentView, request orchd.LifecycleRequestRestart) (bool, bool) {
	var current orchd.Optional[orchd.FormId]
	if view != nil {
		current = view.Form
	}
	switching := request.Form.Set && (!current.Set || request.Form.Value != current.Value)
	if switching {
		return true, true
	}
	return false, current.Set && types.FormStdio(types.FormId(current.Value)) == types.StdioKindPipes
}

// runFormRestart switches the agent to the requested form, or restarts it in the pipes form it has.
func runFormRestart(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart, switching bool) (formRestart, error) {
	if request.Form.Set && switching {
		return switchForm(ctx, state, agent, recorded, types.FormId(request.Form.Value))
	}
	return RestartPipes(ctx, state, agent, recorded)
}

// restartHere restarts an agent this orchd runs. A place whose program is the harness itself is
// relaunched by its environment. Otherwise: type the harness's quit, wait for the shell, then
// launch the planned harness in the same pane; the store moves to the new harness only after the
// old one exits. An agent whose environment takes no input is restarted by its lifecycle
// mechanism, on what it runs now.
func restartHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, request orchd.LifecycleRequestRestart) (*orchd.LifecycleOutcome, error) {
	db := state.Store.Get()
	key := string(agent.ID)
	recorded, err := recordedAdapter(ctx, state, key, types.LifecycleVerbRestart)
	if err != nil {
		return nil, err
	}
	inForm, err := restartInForm(ctx, state, agent, recorded, request)
	if err != nil || inForm != nil {
		return inForm, err
	}
	attached, err := restartAttached(ctx, state, agent, recorded, request)
	if err != nil || attached != nil {
		return attached, err
	}
	route, err := dispatch.ResolveTargetRoute(ctx, state.Backends, db, agent)
	if err != nil {
		return nil, err
	}
	if route != nil && route.Backend.Roles().Relaunching != nil {
		return relaunchInPlace(ctx, state, agent, recorded, request, *route.Backend.Roles().Relaunching, route.Handle)
	}
	return restartInPane(ctx, state, agent, recorded, request)
}

// restartWithoutInput restarts an agent whose environment takes no input by its lifecycle
// mechanism, on what it runs now.
func restartWithoutInput(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) (*orchd.LifecycleOutcome, error) {
	key := string(agent.ID)
	retuned := (request.Harness.Set && types.AdapterId(request.Harness.Value) != recorded.Id) || request.Model.Set
	if retuned {
		return nil, fmt.Errorf("cannot relaunch %s on another harness or model: its environment takes no input. Close it and spawn again.", key)
	}
	// The relaunched harness claims the row afresh, so the old claim goes first.
	if err := reclaimAgent(ctx, state, key, nil); err != nil {
		return nil, err
	}
	return verbAndAwaitBridge(ctx, state, agent, types.LifecycleVerbRestart, orchd.Optional[string]{})
}

// restartInPane types the harness's quit into the agent's pane, waits for the shell, then launches
// the planned harness in the same pane.
func restartInPane(ctx context.Context, state *server.DaemonState, agent types.HereAgent, recorded types.AgentAdapter, request orchd.LifecycleRequestRestart) (*orchd.LifecycleOutcome, error) {
	key := string(agent.ID)
	_, quitText, err := recordedHarness(ctx, state, key, types.LifecycleVerbRestart)
	if err != nil {
		return nil, err
	}
	pane, err := server.InputPaneOf(ctx, state, agent)
	if err != nil {
		return nil, err
	}
	if pane == nil {
		return restartWithoutInput(ctx, state, agent, recorded, request)
	}
	planned, opts, err := planPlacedRelaunch(ctx, state, agent, recorded, request)
	if err != nil {
		return nil, err
	}
	// The pane's shell still holds the old launch's env: the line sets the new one and removes what it dropped.
	line := session.ShellLaunchLine(pane.Input.Shell(), planned.argv, placement.AgentLaunchEnv(opts, nil), policy.PolicyEnvNames(planned.adapter))
	exited, err := server.QuitToShell(ctx, state, *pane, quitText)
	if err != nil {
		return nil, err
	}
	if !exited {
		state.Services.Logger.ForAgent(key).Warn("lifecycle.restart-exit-timeout", orchlog.Text("command", quitText))
		reason := fmt.Sprintf("agent did not exit after %s - skipping relaunch", quitText)
		return outcomeOf(ctx, state, agent, orchd.LifecycleOutcome{Ok: false, Reason: orchd.Some(reason), Command: orchd.Some(planned.command)})
	}
	if err := reclaimAgent(ctx, state, key, &planned.relaunch); err != nil {
		return nil, err
	}
	if err := pane.Input.Submit(ctx, pane.Handle, line); err != nil {
		return nil, err
	}
	return awaitRelaunchedBridge(ctx, state, agent, nil, orchd.Some(planned.command), &planned.relaunch)
}

// lifecycleHere reloads or restarts an agent this orchd runs, ruled on already.
func lifecycleHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, request orchd.LifecycleRequest) (*orchd.LifecycleOutcome, error) {
	head, err := request.AsReload()
	if err != nil {
		return nil, err
	}
	switch string(head.Verb) {
	case string(orchd.Reload):
		return reloadHere(ctx, state, agent)
	case string(orchd.Restart):
		restart, err := request.AsRestart()
		if err != nil {
			return nil, err
		}
		return restartHere(ctx, state, agent, restart)
	default:
		return nil, fmt.Errorf("unknown lifecycle request %v", request)
	}
}

// ApplyLifecycle reloads or restarts an agent where it runs. One on a linked host is relaunched by
// that host's orchd; this host's row then follows it onto the harness and tuning it moved to.
func ApplyLifecycle(ctx context.Context, state *server.DaemonState, params wire.LifecycleParams) (orchd.LifecycleOutcome, error) {
	target, request := params.Target, params.Request
	if err := GovernWrite(ctx, state, target, governanceOfLifecycle(params), state.Services.Logger); err != nil {
		return orchd.LifecycleOutcome{}, err
	}
	return AtAgentHost(ctx, state, target, agentHostActs[orchd.LifecycleOutcome]{
		Here: func(_ context.Context, agent types.HereAgent) (orchd.LifecycleOutcome, error) {
			outcome, err := lifecycleHere(ctx, state, agent, request)
			if err != nil {
				return orchd.LifecycleOutcome{}, err
			}
			return *outcome, nil
		},
		There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (orchd.LifecycleOutcome, error) {
			drive, err := orchd.NewPeerDriveLifecycle(orchd.PeerDriveLifecycle{Action: orchd.PeerDriveLifecycleActionLifecycle, Actor: orchd.NonEmpty(params.Actor), Key: target, Request: request})
			if err != nil {
				return orchd.LifecycleOutcome{}, err
			}
			driven, err := driveOnHost(ctx, state, hostLink, drive)
			if err != nil {
				return orchd.LifecycleOutcome{}, err
			}
			answer, err := driven.AsLifecycle()
			if err != nil {
				return orchd.LifecycleOutcome{}, err
			}
			if answer.Relaunched != nil {
				if err := reclaimAgent(ctx, state, target, answer.Relaunched); err != nil {
					return orchd.LifecycleOutcome{}, err
				}
			}
			return orchd.LifecycleOutcome{Ok: answer.Ok, Reason: answer.Reason, Command: answer.Command, Relaunched: answer.Relaunched, Bridge: answer.Bridge, Form: answer.Form}, nil
		},
	})
}

// governanceOfLifecycle is the governance a lifecycle request carries.
func governanceOfLifecycle(params wire.LifecycleParams) orchd.Governance {
	return orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
}
