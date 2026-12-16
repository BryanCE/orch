package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"math"
	"os"
	"sort"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	commandrefusal "github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// msPerSecond is the milliseconds in one second.
const msPerSecond = 1000

// heldBackend is the held backend the registry holds, typed as the spawn plan takes it.
func heldBackend(backends *registry.Registry) (types.Backend[types.BackendHandle], error) {
	registered, err := backends.Backend(types.BackendIdHeld)
	if err != nil {
		return nil, err
	}
	return registered, nil
}

// headlessBackend is the headless backend the registry holds, typed as the detached spawn runs it.
func headlessBackend(backends *registry.Registry) (types.Backend[types.HeadlessHandle], error) {
	registered, err := backends.Backend(types.BackendIdHeadless)
	if err != nil {
		return nil, err
	}
	headless, ok := registered.Headless()
	if !ok {
		return nil, errors.New("headless backend does not implement the headless handle")
	}
	return headless, nil
}

// Enqueue adds tasks to the queue and wakes the work loop.
func Enqueue(ctx context.Context, state *server.DaemonState, params wire.EnqueueParams) (wire.EnqueueResult, error) {
	scope := types.TaskScopeSelection{AgentId: types.AgentId(params.Scope.AgentId), PackId: types.PackId(params.Scope.PackId), SpaceId: types.SpaceId(params.Scope.SpaceId)}
	tasks, err := queue.AddTasks(ctx, state.Store.Get(), state.Clock(), params.Texts, params.Opts, params.EnqueuedBy, scope)
	if err != nil {
		return wire.EnqueueResult{}, err
	}
	state.Wake.Wake()
	return wire.EnqueueResult{Tasks: tasks}, nil
}

// SpawnHeadless starts an agent. `peer` is the host whose orchd asked for this spawn over its link:
// the agent runs here and carries that host and its spawner as its origin. Absent: asked for on this host.
func SpawnHeadless(ctx context.Context, state *server.DaemonState, params wire.SpawnHeadlessParams, peer orchd.Optional[orchd.HostId]) (wire.SpawnHeadlessResult, error) {
	directory := state.Directory
	view, err := state.Services.SettingsFor(orchd.Some(params.Project))
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	settings := view.Settings
	key := params.Key
	adapter, err := adapters.ResolveAdapter(types.AdapterId(params.Adapter), state.PackageRoot(), state.Presence)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	// Required AND ruled on: a launch with no model runs on whatever the harness
	// defaults to, and a shorthand one gets fuzzy-matched onto whatever registry
	// entry shares a prefix. Both end with the fleet on a model nobody asked for.
	model, err := placement.AdmitModel(settings, adapter, state.Services.Models, params.Model)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	thinking := types.ThinkingLevel(params.Thinking)
	if params.Host != "" {
		if peer.Set {
			return wire.SpawnHeadlessResult{}, fmt.Errorf("cannot spawn %s: a host's orchd asks only for a spawn here, never on a third host", key)
		}
		params.Model = model
		return spawnOnHost(ctx, state, params.Host, params)
	}
	// The host that starts the process builds the launch's policy from its own project; the asking host sends only the read-only request and the role.
	prepared, err := launch.PrepareLaunch(ctx, state, types.LaunchRequest{
		Adapter:  adapter,
		Project:  params.Project,
		Model:    orchd.Some(model),
		Name:     params.Name,
		ReadOnly: params.ReadOnly,
		Worker:   params.Role == "worker",
	}, commandrefusal.Die)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	form, err := spawnForm(state.Backends, params, settings, adapter, peer)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	extension, err := shared.SpawnExtension(adapter, orchd.Some(prepared.Extension), settings.Timeouts.AdapterCommandMS, commandrefusal.Die)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	prompt, err := firstPrompt(ctx, state, params, extension)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	opts := types.BackendSpawnOpts{
		Form:     form,
		Key:      orchd.Some(key),
		Name:     orchd.Some(params.Name),
		Worktree: params.Worktree,
		Env:      prepared.Env,
		OrchDir:  directory,
		Project:  params.Project,
		Cwd:      params.Cwd,
		Prompt:   prompt,
		Model:    orchd.Some(model),
		Thinking: orchd.Some(thinking),
		// The quicklist the harness's own picker gets. It is NOT a second gate: the launch model
		// was ruled on above, and a model outside this list stays launchable.
		PreferredModels: prepared.PreferredModels,
		Tools:           prepared.Tools,
		Workers:         &prepared.Workers,
		Extension:       orchd.Some(prepared.Extension),
		Worker:          orchd.Some(prepared.Worker),
		Lane:            spawnLane(params.Lane),
	}
	if peer.Set {
		if err := admission.AssertHostAdmits(ctx, state.Store.Get(), state.Presence, settings, 1); err != nil {
			return wire.SpawnHeadlessResult{}, err
		}
	}
	return startSpawn(ctx, state, adapter, params, opts, prompt, peer)
}

// startSpawn launches a planned spawn: a form that needs a process orchd holds runs in a held launch;
// a headless form runs detached.
func startSpawn(ctx context.Context, state *server.DaemonState, adapter types.AgentAdapter, params wire.SpawnHeadlessParams, opts types.BackendSpawnOpts, prompt orchd.Optional[string], peer orchd.Optional[orchd.HostId]) (wire.SpawnHeadlessResult, error) {
	if types.FormStdio(opts.Form) != types.StdioKindNone {
		if !peer.Set {
			opts.Spawner = params.Spawner
		} else {
			opts.Origin = &types.AgentOrigin{AskedBy: peer.Value, Spawner: params.Spawner}
		}
		return spawnHeldLaunch(ctx, state, adapter, opts, prompt)
	}
	if !prompt.Set {
		return wire.SpawnHeadlessResult{}, fmt.Errorf("cannot spawn %s: a headless agent needs its prompt at launch", params.Key)
	}
	opts.Spawner = params.Spawner
	return spawnDetached(ctx, state, adapter, params.Key, opts, prompt.Value)
}

// spawnLane is the lane an agent launches on, or absent for none.
func spawnLane(lane orchd.Optional[string]) orchd.Optional[types.Lane] {
	return orchd.Maybe(types.Lane(lane.Value), lane.Set)
}

// spawnForm is the form an agent launches in. A local spawn's plan resolved it already; only a
// linked host's orchd resolves it here.
func spawnForm(backends *registry.Registry, params wire.SpawnHeadlessParams, settings types.OrchSettings, adapter types.AgentAdapter, peer orchd.Optional[orchd.HostId]) (types.FormId, error) {
	if peer.Set {
		held, err := heldBackend(backends)
		if err != nil {
			return "", err
		}
		requested := orchd.Optional[types.FormId]{}
		if params.Form.Set {
			requested = orchd.Some(types.FormId(params.Form.Value))
		}
		selected, err := spawn.SelectSpawnForm(requested, settings.Defaults.Forms, adapter, held, held)
		if err != nil {
			return "", err
		}
		return selected.Form, nil
	}
	if !params.Form.Set {
		return "", fmt.Errorf("cannot spawn %s: no form resolved by the local plan", params.Key)
	}
	return types.FormId(params.Form.Value), nil
}

// firstPrompt is the first prompt, its header composed here, where the agent runs, with its
// project's rules.
func firstPrompt(ctx context.Context, state *server.DaemonState, params wire.SpawnHeadlessParams, extension types.ExtensionRole) (orchd.Optional[string], error) {
	if !params.Prompt.Set || params.Worker == nil {
		return params.Prompt, nil
	}
	project, err := state.Services.SettingsFor(orchd.Some(params.Project))
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	header := types.WorkerHeaderContext{ReadOnly: params.ReadOnly}
	text, err := server.WorkerText(os.Getenv, ctx, state, types.AgentId(params.Key), project, params.Prompt.Value, *params.Worker, header, &extension)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(text), nil
}

// spawnDetached launches a headless agent, detached. It takes its prompt at launch, not as a
// dispatch: its run opens here, before its first report.
func spawnDetached(ctx context.Context, state *server.DaemonState, adapter types.AgentAdapter, key string, opts types.BackendSpawnOpts, prompt string) (wire.SpawnHeadlessResult, error) {
	headless, err := headlessBackend(state.Backends)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	handle, err := headless.Spawn(ctx, adapter, opts)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	if err := server.OpenLaunchRun(state, ctx, state.Store.Get(), key, prompt, state.Clock().UnixMilli()); err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	running, err := headless.Process().Running(ctx, handle)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	encoded, err := json.Marshal(handle)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	process, err := processidentity.HostedHere(running.Pid, running.StartToken)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	return wire.SpawnHeadlessResult{Form: orchd.FormId(opts.Form), Key: key, Backend: orchd.BackendId(headless.ID()), Handle: string(encoded), Process: process}, nil
}

// spawnHeldLaunch starts an agent in a form orchd holds: the form's session driver on pipes for
// one whose session is orchd's; a PTY for a terminal form, its terminal program attached to a
// session orchd holds when the harness's terminal program is a client of a server orchd drives.
func spawnHeldLaunch(ctx context.Context, state *server.DaemonState, adapter types.AgentAdapter, opts types.BackendSpawnOpts, firstPrompt orchd.Optional[string]) (wire.SpawnHeadlessResult, error) {
	form := opts.Form
	if !opts.Key.Set {
		return wire.SpawnHeadlessResult{}, errors.New("cannot spawn: the launch names no key")
	}
	key := opts.Key.Value
	attach := server.TerminalAttach(adapter)
	var launched backends.LaunchedAgent
	var err error
	switch {
	case types.FormSessionOwner(form) == "orchd":
		launched, err = server.StartSessionAgent(ctx, state, adapter, opts, orchd.Optional[string]{}, "new-agent")
	case types.FormStdio(form) == types.StdioKindTerminal && attach != nil:
		launched, err = server.StartAttachedTerminal(ctx, state, adapter, attach, opts, orchd.Optional[string]{}, "new-agent")
	default:
		launched, err = held.StartHeldAgent(ctx, state.Records(), state.Held, adapter, opts, "new-agent", nil, state.Clock)
	}
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	result := wire.SpawnHeadlessResult{Handle: launched.Handle, Process: launched.Process}
	// A spawn with no work idles until its first dispatch.
	if firstPrompt.Set {
		id := util.RandomUUID()
		message := types.OutboxMessageInput{ID: types.DeliveryId(id), Target: key, Payload: types.DispatchPayload{Text: firstPrompt.Value}, CreatedAt: types.Millis(state.Clock())}
		if err := state.Store.Get().InsertOutboxMessage(ctx, message); err != nil {
			return wire.SpawnHeadlessResult{}, err
		}
		server.OutboxQueued(ctx, state.Wake, state.Store.Get())
		state.Wake.Wake()
	}
	result.Form = orchd.FormId(form)
	result.Key = key
	result.Backend = orchd.BackendId(types.BackendIdHeld)
	return result, nil
}

// spawnOnHost starts an agent on a linked host: that host's orchd spawns it, runs it and records
// it. This orchd keeps the reference: the agent row, the host it runs on, and its spawner's lease,
// so the spawner holds it exactly as it holds an agent started here. Its process is that host's.
func spawnOnHost(ctx context.Context, state *server.DaemonState, hostName string, params wire.SpawnHeadlessParams) (wire.SpawnHeadlessResult, error) {
	if params.Worktree != nil {
		return wire.SpawnHeadlessResult{}, fmt.Errorf("a worktree on %s is not made yet; spawn there without --worktree", hostName)
	}
	if params.Cwd == "" {
		return wire.SpawnHeadlessResult{}, fmt.Errorf("a spawn on %s must name the directory there to run in", hostName)
	}
	hostLink, err := state.Hosts.Link(hostName)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	greeting, err := hostLink.RequireUp(ctx)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	// Governed here already; the far orchd runs it for this host, as this host's peer.
	// The agent's project is on that host's disk: the directory there it runs in.
	forwarded := wire.SpawnHeadlessParams{
		Key: params.Key, Name: params.Name, Spawner: params.Spawner, Adapter: params.Adapter, Model: params.Model,
		Thinking: params.Thinking, Prompt: params.Prompt, Worker: params.Worker, Cwd: params.Cwd, Project: params.Cwd,
		ReadOnly: params.ReadOnly, Role: params.Role, Lane: params.Lane, Form: params.Form,
	}
	launched, err := link.Deliver(ctx, hostLink, wire.SpawnHeadlessCall(forwarded), 0)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	thinking := types.ThinkingLevel(params.Thinking)
	_, err = registration.RegisterHostedAgent(ctx, state.Store.Get(), types.HostedSpawnRegistration{
		Form: types.FormId(launched.Form), Key: params.Key, HarnessID: types.AdapterId(params.Adapter), Cwd: params.Cwd, Project: params.Cwd,
		Name: params.Name, Model: params.Model, Thinking: orchd.Some(thinking), Spawner: params.Spawner, Host: greeting.Host,
		Now: orchd.Some(types.Millis(state.Clock())),
	})
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	state.Waits.Agent.Changed(params.Key)
	return launched, nil
}

func governLifecycle(ctx context.Context, state *server.DaemonState, target string, caller *orchd.Caller, actor, actorSpace string, operator, steal, crossSpace orchd.Optional[bool]) error {
	return governWrite(ctx, state, target, writeGovernance(caller, actor, actorSpace, operator, steal, crossSpace), state.Services.Logger)
}

// SetModel switches the model of an agent, here or on its host. It errors when the agent refuses
// or never confirms; the RPC error carries that reason to the caller, so `orch model` can never
// print "accepted" for a model the agent did not take.
func SetModel(ctx context.Context, state *server.DaemonState, params wire.SetModelParams) (wire.SetModelResult, error) {
	target, model := params.Target, params.Model
	if err := governLifecycle(ctx, state, target, params.Caller, params.Actor, params.ActorSpace, params.ActorIsOperator, params.Steal, params.CrossSpace); err != nil {
		return wire.SetModelResult{}, err
	}
	return atAgentHost(ctx, state, target, agentHostActs[wire.SetModelResult]{
		Here: func(_ context.Context, agent types.HereAgent) (wire.SetModelResult, error) {
			return applyModel(ctx, state, agent, model)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.SetModelResult, error) {
			drive, err := orchd.NewPeerDriveModel(orchd.PeerDriveModel{Action: orchd.PeerDriveModelActionModel, Actor: orchd.NonEmpty(params.Actor), Key: target, Model: model})
			if err != nil {
				return wire.SetModelResult{}, err
			}
			answer, err := driveOnHost(ctx, state, hostLink, drive)
			if err != nil {
				return wire.SetModelResult{}, err
			}
			model, err := orchd.ExpectPeerDriveResult[orchd.PeerDriveResultModel](answer)
			if err != nil {
				return wire.SetModelResult{}, err
			}
			return wire.SetModelResult{Ok: orchd.SetModelResultOk(model.Ok), Applied: model.Applied}, nil
		},
	})
}

// deliverAgentControl delivers one action through the control boundary.
func deliverAgentControl(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action types.ControlAction) (types.ControlBoundaryOutcome, error) {
	settings, err := server.AgentSettings(ctx, state, agent.ID)
	if err != nil {
		return nil, err
	}
	return dispatch.DeliverControl(ctx, &state.Links, state.Liveness, state.Backends, state.Directory, dbOf(state), state.Presence, state.Control, state.PackageRoot(), settings, state.Services.Models, agent, action, state.Clock, run.Exec)
}

// applyModel switches the model of an agent this orchd runs, ruled on already.
func applyModel(ctx context.Context, state *server.DaemonState, agent types.HereAgent, model string) (wire.SetModelResult, error) {
	id := util.RandomUUID()
	outcome, err := deliverAgentControl(ctx, state, agent, types.ControlModel{Model: model, Id: types.DeliveryId(id)})
	if err != nil {
		return wire.SetModelResult{}, err
	}
	// A boundary answer is the refusal itself: reporting the model applied would hide it.
	switch held := outcome.(type) {
	case types.ControlBoundaryAnswerOutcome:
		return wire.SetModelResult{}, errors.New(held.Text)
	case types.ControlBoundaryInvokeOutcome:
	}
	return wire.SetModelResult{Ok: true, Applied: model}, nil
}

// closeAgent closes an agent. Close is the SECOND ending verb. The process is gone; an
// `agent_endings` row is written, row and history stay, and only `reap` deletes. An agent that had
// already ended, or whose row the reaper already deleted, is left as it is and nothing is
// published twice: closing what is gone is a no-op, never an error.
func closeAgent(ctx context.Context, state *server.DaemonState, params wire.AgentClosedParams) error {
	db := state.Store.Get()
	key := params.Key
	view, err := db.AgentView(ctx, types.AgentId(key))
	if err != nil {
		return err
	}
	// Closing ends its panes here too, even for an agent that had already stopped: a pane
	// following an agent on another host would otherwise wait on a screen that never comes.
	name := key
	if view != nil {
		name = view.Name
	}
	state.Hosts.EndScreen(key, fmt.Sprintf("%s was closed", name))
	if view == nil || view.EndedAt.Set {
		return nil
	}
	// The status row is the boundary: a state it does not carry, or one orch
	// does not know, means the agent had already left.
	oldState, err := stateBeforeClose(ctx, state, key)
	if err != nil {
		return err
	}
	closedBy, err := knownCloser(ctx, db, params.Actor)
	if err != nil {
		return err
	}
	if err := db.EndAgent(ctx, types.AgentId(key), state.Clock().UnixMilli(), closedBy); err != nil {
		return err
	}
	// The event is the TypeScript notify object, published as the notify union the server carries.
	agent := view.Name
	notification, err := orchd.NewNotifyEventClosed(orchd.NotifyEventClosed{
		Key:      key,
		Host:     view.Environment.Host,
		Space:    view.Environment.Space.Value,
		Agent:    orchd.Some(agent),
		Name:     orchd.PatchSet(view.Name),
		OldState: oldState,
		NewState: orchd.NotifyEventClosedNewStateClosed,
		Ts:       state.Clock().UTC().Format("2006-01-02T15:04:05.000Z"),
	})
	if err != nil {
		return err
	}
	server.PublishFromOrchd(state, notification)
	return nil
}

// stateBeforeClose is the state the agent's status row carries, or exited when it carries none orch knows.
func stateBeforeClose(ctx context.Context, state *server.DaemonState, key string) (orchd.AgentState, error) {
	entry, err := state.Presence.PresenceEntry(ctx, types.AgentId(key))
	if err != nil {
		return "", err
	}
	if entry != nil && entry.Status != nil && orchd.AgentState(entry.Status.State).Valid() {
		return agentstate.ParseAgentState(entry.Status.State), nil
	}
	return orchd.AgentState("exited"), nil
}

// knownCloser is the actor that closes an agent when the store knows it as an agent, and empty otherwise.
func knownCloser(ctx context.Context, db *store.Store, actor string) (string, error) {
	if actor == "" {
		return "", nil
	}
	view, err := db.AgentView(ctx, types.AgentId(actor))
	if err != nil || view == nil {
		return "", err
	}
	return actor, nil
}

// ClearSession gives an agent a clean session where it runs, and answers once it is back and
// idle. Ruled on here; an agent on a linked host is cleared by that host's orchd, which waits on
// its own agent.
func ClearSession(ctx context.Context, state *server.DaemonState, params wire.ClearSessionParams) (wire.ClearSessionResult, error) {
	target := params.Target
	if err := governLifecycle(ctx, state, target, params.Caller, params.Actor, params.ActorSpace, params.ActorIsOperator, params.Steal, params.CrossSpace); err != nil {
		return wire.ClearSessionResult{}, err
	}
	return atAgentHost(ctx, state, target, agentHostActs[wire.ClearSessionResult]{
		Here: func(_ context.Context, agent types.HereAgent) (wire.ClearSessionResult, error) {
			return clearHere(ctx, state, agent)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.ClearSessionResult, error) {
			drive, err := orchd.NewPeerDriveClear(orchd.PeerDriveClear{Action: orchd.PeerDriveClearActionClear, Actor: orchd.NonEmpty(params.Actor), Key: target})
			if err != nil {
				return wire.ClearSessionResult{}, err
			}
			answer, err := driveOnHost(ctx, state, hostLink, drive)
			if err != nil {
				return wire.ClearSessionResult{}, err
			}
			cleared, err := orchd.ExpectPeerDriveResult[orchd.PeerDriveResultClear](answer)
			if err != nil {
				return wire.ClearSessionResult{}, err
			}
			return wire.ClearSessionResult{Ok: orchd.OkOk(cleared.Ok)}, nil
		},
	})
}

// abortHint is the next step for an agent whose turn will not end on its own.
func abortHint(name string) string {
	return fmt.Sprintf("Run orch abort %s to stop its turn, then try again, or orch close %s and spawn a fresh agent.", name, name)
}

// clearHere clears the session of an agent this orchd runs, ruled on already: the harness that
// comes back claims the row afresh, so the old claim goes first. answers once the agent reports
// idle from a status newer than the clear; a stale idle is the old session answering for the new one.
func clearHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (wire.ClearSessionResult, error) {
	db := state.Store.Get()
	key := string(agent.ID)
	name, err := agentNameOr(ctx, db, key)
	if err != nil {
		return wire.ClearSessionResult{}, err
	}
	before, err := db.SelectAgentStatus(ctx, types.AgentId(key))
	if err != nil {
		return wire.ClearSessionResult{}, err
	}
	// A session mid-turn queues the clear behind its turn, so the wait below would only time out.
	if before != nil && before.State == "working" {
		return wire.ClearSessionResult{}, fmt.Errorf("%s is mid-turn (working), so its session cannot be cleared. %s", name, abortHint(name))
	}
	sentAt := state.Clock().UnixMilli()
	if err := db.ReclaimAgent(ctx, types.AgentId(key)); err != nil {
		return wire.ClearSessionResult{}, err
	}
	if err := applyVerb(ctx, state, agent, types.LifecycleVerbReset); err != nil {
		return wire.ClearSessionResult{}, err
	}
	if err := awaitClearedIdle(ctx, state, key, name, before, sentAt); err != nil {
		return wire.ClearSessionResult{}, err
	}
	return wire.ClearSessionResult{Ok: true}, nil
}

// agentNameOr is the agent's name, or its key when the store holds no row for it.
func agentNameOr(ctx context.Context, db *store.Store, key string) (string, error) {
	view, err := db.AgentView(ctx, types.AgentId(key))
	if err != nil || view == nil {
		return key, err
	}
	return view.Name, nil
}

// awaitClearedIdle waits for the agent to report idle from a status newer than the clear sent at
// sentAt, and fails with its last state when it does not within the reset timeout.
func awaitClearedIdle(ctx context.Context, state *server.DaemonState, key, name string, before *orchd.AgentStatusRow, sentAt int64) error {
	db := state.Store.Get()
	current, err := state.Services.Settings.Current()
	if err != nil {
		return err
	}
	readyMs, pollMs := current.Timeouts.ResetReadyMS, current.Timeouts.ResetPollMS
	idleAfterClear := func() (bool, error) {
		status, err := db.SelectAgentStatus(ctx, types.AgentId(key))
		if err != nil {
			return false, err
		}
		return status != nil &&
			(before == nil || status.UpdatedAt > before.UpdatedAt) &&
			status.UpdatedAt >= float64(sentAt-pollMs) &&
			status.State == "idle", nil
	}
	ready, err := state.Waits.Status.SettledWithin(ctx, []string{key}, time.Duration(readyMs)*time.Millisecond, idleAfterClear)
	if err != nil || ready {
		return err
	}
	last := "unknown"
	status, err := db.SelectAgentStatus(ctx, types.AgentId(key))
	if err != nil {
		return err
	}
	if status != nil {
		last = string(status.State)
	}
	return fmt.Errorf("Reset %s failed: it did not become ready within %ds; its last state is %s. %s", name, int64(math.Round(float64(readyMs)/msPerSecond)), last, abortHint(name))
}

// applyVerb applies a lifecycle verb to an agent this orchd runs, ruled on already.
func applyVerb(ctx context.Context, state *server.DaemonState, agent types.HereAgent, verb types.LifecycleVerb) error {
	outcome, err := deliverAgentControl(ctx, state, agent, types.ControlLifecycle{Verb: verb})
	if err != nil {
		return err
	}
	// A boundary answer is the refusal itself: waiting on a verb never sent only times out.
	switch held := outcome.(type) {
	case types.ControlBoundaryAnswerOutcome:
		return fmt.Errorf("cannot %s %s: %s", verb, string(agent.ID), held.Text)
	case types.ControlBoundaryInvokeOutcome:
	}
	return nil
}

// Reclaim lets an agent's row be claimed afresh, and records the relaunch it is about to make.
func Reclaim(ctx context.Context, db *store.Store, params wire.ReclaimParams, now time.Time) (wire.ReclaimResult, error) {
	if err := db.ReclaimAgent(ctx, types.AgentId(params.Target)); err != nil {
		return wire.ReclaimResult{}, err
	}
	if relaunch := params.Relaunch; relaunch != nil {
		at := now.UnixMilli()
		if err := db.SetHarness(ctx, types.AgentId(params.Target), types.AdapterId(relaunch.HarnessId), at); err != nil {
			return wire.ReclaimResult{}, err
		}
		if err := db.SetExtension(ctx, types.AgentId(params.Target), at, types.ExtensionName(relaunch.Extension)); err != nil {
			return wire.ReclaimResult{}, err
		}
		thinking := string(relaunch.Thinking)
		if err := db.SetTuning(ctx, types.AgentId(params.Target), at, types.TuningValues{Model: relaunch.Model, Thinking: orchd.Some(thinking)}); err != nil {
			return wire.ReclaimResult{}, err
		}
	}
	return wire.ReclaimResult{Ok: true}, nil
}

// reclaimAgent frees an agent's row for its relaunched harness to claim, on the harness and tuning of relaunch when set.
func reclaimAgent(ctx context.Context, state *server.DaemonState, key string, relaunch *orchd.Relaunch) error {
	_, err := Reclaim(ctx, dbOf(state), wire.ReclaimParams{Target: key, Relaunch: relaunch}, state.Clock())
	return err
}

// MoveHandle records that the pane moved; the agent did not become a different agent. The handle
// is an interval on its own axis, so the old one closes and a new one opens.
func MoveHandle(ctx context.Context, db *store.Store, params wire.SetHandleParams, now time.Time) (wire.SetHandleResult, error) {
	view, err := db.AgentView(ctx, types.AgentId(params.Target))
	if err != nil {
		return wire.SetHandleResult{}, err
	}
	if view == nil {
		return wire.SetHandleResult{}, fmt.Errorf("agent %s does not exist", params.Target)
	}
	// A handle names a pane on this machine: only an agent here has one.
	agent, err := processplace.PlaceHere(ctx, db, params.Target)
	if err != nil {
		return wire.SetHandleResult{}, err
	}
	if err := db.SetHandle(ctx, agent, now.UnixMilli(), params.Handle); err != nil {
		return wire.SetHandleResult{}, err
	}
	return wire.SetHandleResult{Ok: true}, nil
}

// changeQuestion runs one change to an agent's question and tells the waiters.
func changeQuestion(ctx context.Context, state *server.DaemonState, agentID types.AgentId, change func(db *store.Store) error) error {
	db := state.Store.Get()
	agent, err := db.AgentByID(ctx, agentID)
	if err != nil {
		return err
	}
	if agent == nil {
		return fmt.Errorf("question agent %s does not exist", agentID)
	}
	if err := change(db); err != nil {
		return err
	}
	state.Waits.Question.Changed(string(agentID))
	return nil
}

// RecordAgentQuestion records the question an agent asks.
func RecordAgentQuestion(ctx context.Context, state *server.DaemonState, params wire.QuestionParams) (wire.QuestionResult, error) {
	var options []orchd.QuestionOption
	if params.Options != nil {
		options = params.Options
	}
	err := changeQuestion(ctx, state, types.AgentId(params.AgentId), func(db *store.Store) error {
		return db.RecordQuestion(ctx, store.QuestionInput{ID: types.QuestionId(params.QuestionId), AgentID: types.AgentId(params.AgentId), Question: params.Question, AskedAt: int64(params.AskedAt), Options: options}, true)
	})
	if err != nil {
		return wire.QuestionResult{}, err
	}
	return wire.QuestionResult{Ok: true}, nil
}

// DropAgentQuestion drops a question an agent asked.
func DropAgentQuestion(ctx context.Context, state *server.DaemonState, params wire.DropQuestionParams) (wire.DropQuestionResult, error) {
	err := changeQuestion(ctx, state, types.AgentId(params.AgentId), func(db *store.Store) error {
		return db.DropQuestion(ctx, params.QuestionId, state.Clock().UnixMilli())
	})
	if err != nil {
		return wire.DropQuestionResult{}, err
	}
	return wire.DropQuestionResult{Ok: true}, nil
}

// AwaitAnswer holds one request open until its question settles or the caller's wait elapses.
func AwaitAnswer(ctx context.Context, state *server.DaemonState, params wire.AwaitAnswerParams) (wire.AwaitAnswerResult, error) {
	db := state.Store.Get()
	var last orchd.AwaitAnswerResult
	settled, err := state.Waits.Question.SettledWithin(ctx, []string{params.AgentId}, time.Duration(params.WaitMs)*time.Millisecond, func() (bool, error) {
		row, err := db.QuestionByID(ctx, params.QuestionId)
		if err != nil {
			return false, err
		}
		if row == nil || row.AgentID != types.AgentId(params.AgentId) {
			return false, fmt.Errorf("question %s is not a question of %s", params.QuestionId, params.AgentId)
		}
		if !row.AnsweredAt.Set {
			return false, nil
		}
		if !row.Answer.Set {
			last, err = orchd.NewAwaitAnswerResultDropped(orchd.AwaitAnswerResultDropped{State: orchd.Dropped})
			return true, err
		}
		options, err := db.QuestionOptionsOf(ctx, row.ID)
		if err != nil {
			return false, err
		}
		var optionID orchd.Optional[string]
		for _, option := range options {
			if option.Label == row.Answer.Value {
				id := option.Id
				optionID = orchd.Some(id)
				break
			}
		}
		last, err = orchd.NewAwaitAnswerResultAnswered(orchd.AwaitAnswerResultAnswered{State: orchd.Answered, Answer: row.Answer.Value, OptionId: optionID})
		return true, err
	})
	if err != nil {
		return wire.AwaitAnswerResult{}, err
	}
	if !settled {
		return orchd.NewAwaitAnswerResultPending(orchd.AwaitAnswerResultPending{State: orchd.Pending})
	}
	return last, nil
}

// questionVisibleTo is what an operator sees, every question; anyone else sees only the agents it holds.
func questionVisibleTo(ctx context.Context, db *store.Store, credential orchd.Caller) (func(agentID types.AgentId) (bool, error), error) {
	kind, err := authority.CallerKindOf(ctx, db, credential)
	if err != nil {
		return nil, err
	}
	if kind == orchd.CallerKindOperator {
		return func(types.AgentId) (bool, error) { return true, nil }, nil
	}
	self, err := selfid.SelfIdentityOf(ctx, db, credential)
	if err != nil {
		return nil, err
	}
	if self == nil {
		return func(types.AgentId) (bool, error) { return false, nil }, nil
	}
	caller := self.ID
	return func(agentID types.AgentId) (bool, error) { return db.HoldsLease(ctx, agentID, string(caller)) }, nil
}

// questionView is one pending question as every reader sees it, from the store of the host its
// agent runs on.
func questionView(ctx context.Context, db *store.Store, row store.PendingQuestionRow) (orchd.PendingQuestion, error) {
	agent, err := db.AgentByID(ctx, row.AgentID)
	if err != nil {
		return orchd.PendingQuestion{}, err
	}
	var name orchd.Optional[string]
	if agent != nil {
		name = orchd.Some(agent.Name)
	}
	host, err := server.HeldAgentHost(ctx, db, string(row.AgentID))
	if err != nil {
		return orchd.PendingQuestion{}, err
	}
	space, err := selfid.SpaceOfAgent(ctx, db, string(row.AgentID))
	if err != nil {
		return orchd.PendingQuestion{}, err
	}
	return orchd.PendingQuestion{
		QuestionId: string(row.ID),
		AgentId:    string(row.AgentID),
		Key:        string(row.AgentID),
		Name:       name,
		Host:       host,
		Space:      space,
		Question:   row.Question,
		Options:    row.Options,
		AskedAt:    float64(row.AskedAt),
	}, nil
}

// linkedHostsRunningAgents is the linked hosts that run an agent this host holds a live row for:
// where its agents' questions and grant requests wait.
func linkedHostsRunningAgents(ctx context.Context, state *server.DaemonState) ([]store.LinkedHost, error) {
	db := state.Store.Get()
	names, err := db.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	identity, err := hosts.HostIdentity()
	if err != nil {
		return nil, err
	}
	ids, err := db.HostsRunningLiveAgents(ctx, identity.Id)
	if err != nil {
		return nil, err
	}
	linked := []store.LinkedHost{}
	for _, id := range ids {
		if host, ok := names[id]; ok {
			linked = append(linked, host)
		}
	}
	return linked, nil
}

// hostAnswer is what one linked host answered.
type hostAnswer[T any] struct {
	host   string
	Answer T
}

// hostUnreachable is why one linked host gave no answer.
type hostUnreachable struct {
	Host   string
	reason string
}

// linkedAnswers is what each linked host answered, and why each other host gave no answer.
type linkedAnswers[T any] struct {
	answers     []hostAnswer[T]
	unreachable []hostUnreachable
}

// askLinkedHosts asks each linked host running this host's agents with `ask`, all at once. A host
// whose ask fails is unreachable.
func askLinkedHosts[T any](ctx context.Context, state *server.DaemonState, ask func(ctx context.Context, host store.LinkedHost) (T, error)) (linkedAnswers[T], error) {
	asked, err := linkedHostsRunningAgents(ctx, state)
	if err != nil {
		return linkedAnswers[T]{}, err
	}
	answers, errs := util.Concurrently(asked, func(_ int, host store.LinkedHost) (T, error) {
		return ask(ctx, host)
	})
	result := linkedAnswers[T]{answers: []hostAnswer[T]{}, unreachable: []hostUnreachable{}}
	for index, host := range asked {
		if errs[index] == nil {
			result.answers = append(result.answers, hostAnswer[T]{host: host.Name, Answer: answers[index]})
		} else {
			result.unreachable = append(result.unreachable, hostUnreachable{Host: host.Name, reason: errs[index].Error()})
		}
	}
	return result, nil
}

// linkedQuestions is the questions the agents on each linked host are asking, asked of that
// host's orchd: a question stays in the store of the host its agent runs on. A host that does not
// answer costs its questions only; the miss is logged.
func linkedQuestions(ctx context.Context, state *server.DaemonState) ([]orchd.PendingQuestion, error) {
	linked, err := askLinkedHosts(ctx, state, func(ctx context.Context, host store.LinkedHost) ([]orchd.PendingQuestion, error) {
		hostLink, err := state.Hosts.Link(host.Name)
		if err != nil {
			return nil, err
		}
		answer, err := link.Deliver(ctx, hostLink, wire.PeerQuestionsCall(wire.PeerQuestionsParams{}), 0)
		if err != nil {
			return nil, err
		}
		return answer.Questions, nil
	})
	if err != nil {
		return nil, err
	}
	for _, missed := range linked.unreachable {
		state.Services.Logger.Warn("questions.host-unanswered", orchlog.Text("host", missed.Host), orchlog.Text("error", missed.reason))
	}
	questions := []orchd.PendingQuestion{}
	for _, answer := range linked.answers {
		questions = append(questions, answer.Answer...)
	}
	return questions, nil
}

// ListPendingQuestions lists the pending questions the caller may see, here and on linked hosts,
// newest first.
func ListPendingQuestions(ctx context.Context, state *server.DaemonState, params wire.QuestionsParams) (wire.QuestionsResult, error) {
	db := state.Store.Get()
	visible, err := questionVisibleTo(ctx, db, params.Caller)
	if err != nil {
		return wire.QuestionsResult{}, err
	}
	pending, err := db.PendingQuestions(ctx)
	if err != nil {
		return wire.QuestionsResult{}, err
	}
	questions := []orchd.PendingQuestion{}
	for _, row := range pending {
		ok, err := visible(row.AgentID)
		if err != nil {
			return wire.QuestionsResult{}, err
		}
		if !ok {
			continue
		}
		view, err := questionView(ctx, db, row)
		if err != nil {
			return wire.QuestionsResult{}, err
		}
		questions = append(questions, view)
	}
	there, err := linkedQuestions(ctx, state)
	if err != nil {
		return wire.QuestionsResult{}, err
	}
	for _, view := range there {
		ok, err := visible(types.AgentId(view.AgentId))
		if err != nil {
			return wire.QuestionsResult{}, err
		}
		if ok {
			questions = append(questions, view)
		}
	}
	sort.SliceStable(questions, func(left, right int) bool { return questions[right].AskedAt < questions[left].AskedAt })
	return wire.QuestionsResult{Questions: questions}, nil
}
