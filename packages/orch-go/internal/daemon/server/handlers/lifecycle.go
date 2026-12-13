package handlers

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	commandrefusal "github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// msPerSecond is the milliseconds in one second.
const msPerSecond = 1000

// randomUUID is a random version 4 UUID.
func randomUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// refuseWith is the refusal a launch or a spawn raises: the command refusal the message names.
func refuseWith(message string) error { return commandrefusal.Die(message) }

// heldBackend is the held backend the registry holds, typed as the spawn plan takes it.
func heldBackend() (types.Backend[types.BackendHandle], error) {
	held, ok := registry.HeldBackend.Unwrap().(types.Backend[types.BackendHandle])
	if !ok {
		return nil, errors.New("held backend does not implement the selected backend handle")
	}
	return held, nil
}

// headlessBackend is the headless backend the registry holds, typed as the detached spawn runs it.
func headlessBackend() (types.Backend[types.HeadlessHandle], error) {
	headless, ok := registry.HeadlessBackend.Unwrap().(types.Backend[types.HeadlessHandle])
	if !ok {
		return nil, errors.New("headless backend does not implement the headless handle")
	}
	return headless, nil
}

// Enqueue adds tasks to the queue and wakes the work loop.
func Enqueue(ctx context.Context, state *server.DaemonState, params wire.EnqueueParams) (wire.EnqueueResult, error) {
	scope := types.TaskScopeSelection{AgentId: params.Scope.AgentID, PackId: params.Scope.PackID, SpaceId: params.Scope.SpaceID}
	tasks, err := queue.AddTasks(ctx, state.Store.Get(), params.Texts, params.Opts, params.EnqueuedBy, scope)
	if err != nil {
		return wire.EnqueueResult{}, err
	}
	state.Wake.Wake()
	return wire.EnqueueResult{Tasks: tasks}, nil
}

// SpawnHeadless starts an agent. `peer` is the host whose orchd asked for this spawn over its link:
// the agent runs here and carries that host and its spawner as its origin. Nil: asked for on this host.
func SpawnHeadless(ctx context.Context, state *server.DaemonState, params wire.SpawnHeadlessParams, peer *types.HostId) (wire.SpawnHeadlessResult, error) {
	directory := state.Directory
	view, err := state.Services.SettingsFor(&params.Project)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	settings := view.Settings
	key := params.Key
	adapter, err := adapters.ResolveAdapter(params.Adapter, state.PackageRoot(), state.Store.Get())
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	// Required AND ruled on: a launch with no model runs on whatever the harness
	// defaults to, and a shorthand one gets fuzzy-matched onto whatever registry
	// entry shares a prefix. Both end with the fleet on a model nobody asked for.
	model, err := authority.AdmitModel(settings, adapter, state.Services.Models, params.Model)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	thinking := types.ThinkingLevel(params.Thinking)
	if params.Host != nil {
		if peer != nil {
			return wire.SpawnHeadlessResult{}, fmt.Errorf("cannot spawn %s: a host's orchd asks only for a spawn here, never on a third host", key)
		}
		params.Model = model
		return spawnOnHost(ctx, state, *params.Host, params)
	}
	// The host that starts the process builds the launch's policy from its own project; the asking host sends only the read-only request and the role.
	prepared, err := launch.PrepareLaunch(ctx, state, types.LaunchRequest{
		Adapter:  adapter,
		Project:  params.Project,
		Model:    &model,
		Name:     params.Name,
		ReadOnly: params.ReadOnly,
		Worker:   params.Role == "worker",
	}, refuseWith)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	form, err := spawnForm(params, settings, adapter, peer)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	extension, err := shared.SpawnExtension(adapter, &prepared.Extension, settings.Timeouts.AdapterCommandMS, refuseWith)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	prompt, err := firstPrompt(ctx, state, params, extension)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	opts := types.BackendSpawnOpts{
		Form:     form,
		Key:      &key,
		Name:     &params.Name,
		Worktree: spawnWorktree(params.Worktree),
		Env:      prepared.Env,
		OrchDir:  directory,
		Project:  params.Project,
		Cwd:      params.Cwd,
		Prompt:   prompt,
		Model:    &model,
		Thinking: &thinking,
		// The quicklist the harness's own picker gets. It is NOT a second gate: the launch model
		// was ruled on above, and a model outside this list stays launchable.
		PreferredModels: prepared.PreferredModels,
		Tools:           prepared.Tools,
		Workers:         &prepared.Workers,
		Extension:       &prepared.Extension,
		Worker:          &prepared.Worker,
		Lane:            spawnLane(params.Lane),
	}
	if peer != nil {
		if err := admission.AssertHostAdmits(ctx, state.Store.Get(), settings, 1); err != nil {
			return wire.SpawnHeadlessResult{}, err
		}
	}
	// A form that needs a process orchd holds runs in a held launch; a headless form runs detached.
	if types.FormStdio[form] != types.StdioKindNone {
		if peer == nil {
			opts.Spawner = params.Spawner
		} else {
			opts.Origin = &types.AgentOrigin{AskedBy: *peer, Spawner: params.Spawner}
		}
		return SpawnHeldLaunch(ctx, state, adapter, opts, prompt)
	}
	if prompt == nil {
		return wire.SpawnHeadlessResult{}, fmt.Errorf("cannot spawn %s: a headless agent needs its prompt at launch", key)
	}
	opts.Spawner = params.Spawner
	return spawnDetached(ctx, state, adapter, key, opts, *prompt)
}

// spawnWorktree is the worktree an agent launches into, or nil for none.
func spawnWorktree(worktree *orchd.AgentWorktree) *types.AgentWorktree {
	if worktree == nil {
		return nil
	}
	return &types.AgentWorktree{
		Path:     worktree.Path,
		Branch:   worktree.Branch,
		Base:     worktree.Base,
		Provider: types.WorktreeProviderId(worktree.Provider),
	}
}

// spawnLane is the lane an agent launches on, or nil for none.
func spawnLane(lane *string) *types.Lane {
	if lane == nil {
		return nil
	}
	converted := types.Lane(*lane)
	return &converted
}

// spawnForm is the form an agent launches in. A local spawn's plan resolved it already; only a
// linked host's orchd resolves it here.
func spawnForm(params wire.SpawnHeadlessParams, settings types.OrchSettings, adapter types.AgentAdapter, peer *types.HostId) (types.FormId, error) {
	if peer != nil {
		held, err := heldBackend()
		if err != nil {
			return "", err
		}
		var requested *types.FormId
		if params.Form != nil {
			form := types.FormId(*params.Form)
			requested = &form
		}
		selected, err := spawn.SelectSpawnForm(requested, settings.Defaults.Forms, adapter, held, held)
		if err != nil {
			return "", err
		}
		return selected.Form, nil
	}
	if params.Form == nil {
		return "", fmt.Errorf("cannot spawn %s: no form resolved by the local plan", params.Key)
	}
	return types.FormId(*params.Form), nil
}

// firstPrompt is the first prompt, its header composed here, where the agent runs, with its
// project's rules.
func firstPrompt(ctx context.Context, state *server.DaemonState, params wire.SpawnHeadlessParams, extension types.ExtensionRole) (*string, error) {
	if params.Prompt == nil || params.Worker == nil {
		return params.Prompt, nil
	}
	project, err := state.Services.SettingsFor(&params.Project)
	if err != nil {
		return nil, err
	}
	var header types.WorkerHeaderContext
	if params.ReadOnly != nil {
		readOnly := types.ReadOnly(*params.ReadOnly)
		header.ReadOnly = &readOnly
	}
	text, err := server.WorkerText(os.Getenv, ctx, state, params.Key, project, *params.Prompt, *params.Worker, header, &extension)
	if err != nil {
		return nil, err
	}
	return &text, nil
}

// spawnDetached launches a headless agent, detached. It takes its prompt at launch, not as a
// dispatch: its run opens here, before its first report.
func spawnDetached(ctx context.Context, state *server.DaemonState, adapter types.AgentAdapter, key string, opts types.BackendSpawnOpts, prompt string) (wire.SpawnHeadlessResult, error) {
	headless, err := headlessBackend()
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	handle, err := headless.Spawn(ctx, adapter, opts)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	if err := server.OpenLaunchRun(ctx, state.Store.Get(), key, prompt, time.Now().UnixMilli()); err != nil {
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
	process, err := localprocess.HostedHere(running.Pid, running.StartToken)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	return wire.SpawnHeadlessResult{Form: orchd.FormId(opts.Form), Key: key, Backend: orchd.BackendId(headless.ID()), Handle: string(encoded), Process: process}, nil
}

// SpawnHeldLaunch starts an agent in a form orchd holds: the form's session driver on pipes for
// one whose session is orchd's; a PTY for a terminal form, its terminal program attached to a
// session orchd holds when the harness's terminal program is a client of a server orchd drives.
func SpawnHeldLaunch(ctx context.Context, state *server.DaemonState, adapter types.AgentAdapter, opts types.BackendSpawnOpts, firstPrompt *string) (wire.SpawnHeadlessResult, error) {
	form := opts.Form
	if opts.Key == nil {
		return wire.SpawnHeadlessResult{}, errors.New("cannot spawn: the launch names no key")
	}
	key := *opts.Key
	attach := server.TerminalAttach(adapter)
	var launched backends.LaunchedAgent
	var err error
	switch {
	case types.FormSessionOwner[form] == "orchd":
		launched, err = server.StartSessionAgent(ctx, state, adapter, opts, nil, "new-agent")
	case types.FormStdio[form] == types.StdioKindTerminal && attach != nil:
		launched, err = server.StartAttachedTerminal(ctx, state, adapter, attach, opts, nil, "new-agent")
	default:
		launched, err = registry.StartHeldAgent(ctx, state.Store.Get(), state.Held, adapter, opts, "new-agent", nil)
	}
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	result := wire.SpawnHeadlessResult{Handle: launched.Handle, Process: launched.Process}
	// A spawn with no work idles until its first dispatch.
	if firstPrompt != nil {
		id, err := randomUUID()
		if err != nil {
			return wire.SpawnHeadlessResult{}, err
		}
		message := types.OutboxMessageInput{ID: id, Target: key, Payload: map[string]any{"action": "dispatch", "text": *firstPrompt}}
		if err := state.Store.Get().InsertOutboxMessage(ctx, message); err != nil {
			return wire.SpawnHeadlessResult{}, err
		}
		state.Wake.Wake()
	}
	result.Form = orchd.FormId(form)
	result.Key = key
	result.Backend = orchd.BackendId(registry.HeldBackend.ID())
	return result, nil
}

// spawnOnHost starts an agent on a linked host: that host's orchd spawns it, runs it and records
// it. This orchd keeps the reference: the agent row, the host it runs on, and its spawner's lease,
// so the spawner holds it exactly as it holds an agent started here. Its process is that host's.
func spawnOnHost(ctx context.Context, state *server.DaemonState, hostName string, params wire.SpawnHeadlessParams) (wire.SpawnHeadlessResult, error) {
	if params.Worktree != nil {
		return wire.SpawnHeadlessResult{}, fmt.Errorf("a worktree on %s is not made yet; spawn there without --worktree", hostName)
	}
	if params.Cwd == nil {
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
		Thinking: params.Thinking, Prompt: params.Prompt, Worker: params.Worker, Cwd: params.Cwd, Project: *params.Cwd,
		ReadOnly: params.ReadOnly, Role: params.Role, Lane: params.Lane, Form: params.Form,
	}
	launched, err := link.Deliver[wire.SpawnHeadlessResult](ctx, hostLink, "spawn-headless", forwarded, 0)
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	thinking := types.ThinkingLevel(params.Thinking)
	_, err = registration.RegisterHostedAgent(ctx, state.Store.Get(), types.HostedSpawnRegistration{
		Form: types.FormId(launched.Form), Key: params.Key, HarnessID: params.Adapter, Cwd: *params.Cwd, Project: params.Cwd,
		Name: params.Name, Model: params.Model, Thinking: &thinking, Spawner: params.Spawner, Host: greeting.Host,
	})
	if err != nil {
		return wire.SpawnHeadlessResult{}, err
	}
	return launched, nil
}

// SetModel switches the model of an agent, here or on its host. It errors when the agent refuses
// or never confirms; the RPC error carries that reason to the caller, so `orch model` can never
// print "accepted" for a model the agent did not take.
func SetModel(ctx context.Context, state *server.DaemonState, params wire.SetModelParams) (wire.SetModelResult, error) {
	target, model := params.Target, params.Model
	governance := orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
	if err := GovernWrite(ctx, state, target, governance, types.LogContext{}); err != nil {
		return wire.SetModelResult{}, err
	}
	return AtAgentHost(ctx, state, target, AgentHostActs[wire.SetModelResult]{
		Here: func(_ context.Context, agent types.HereAgent) (wire.SetModelResult, error) {
			return ApplyModel(ctx, state, agent, model)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.SetModelResult, error) {
			var drive orchd.PeerDrive
			if err := drive.FromPeerDrive2(orchd.PeerDrive2{Action: orchd.PeerDrive2ActionModel, Actor: params.Actor, Key: target, Model: model}); err != nil {
				return wire.SetModelResult{}, err
			}
			answer, err := DriveOnHost(ctx, state, hostLink, drive)
			if err != nil {
				return wire.SetModelResult{}, err
			}
			applied, err := answer.AsModel()
			if err != nil {
				return wire.SetModelResult{}, err
			}
			return wire.SetModelResult{Ok: orchd.SetModelResultOk(applied.Ok), Applied: applied.Applied}, nil
		},
	})
}

// ApplyModel switches the model of an agent this orchd runs, ruled on already.
func ApplyModel(ctx context.Context, state *server.DaemonState, agent types.HereAgent, model string) (wire.SetModelResult, error) {
	settings, err := server.AgentSettings(ctx, state, string(agent.ID))
	if err != nil {
		return wire.SetModelResult{}, err
	}
	id, err := randomUUID()
	if err != nil {
		return wire.SetModelResult{}, err
	}
	outcome, err := dispatch.DeliverControl(ctx, state.Directory, state.Store.Get(), state.PackageRoot(), settings, state.Services.Models, agent, types.ControlModel{Model: model, Id: id}, time.Now, run.Exec)
	if err != nil {
		return wire.SetModelResult{}, err
	}
	// A boundary answer is the refusal itself: reporting the model applied would hide it.
	if refusal, answered := outcome.(types.ControlBoundaryAnswerOutcome); answered {
		return wire.SetModelResult{}, errors.New(refusal.Text)
	}
	return wire.SetModelResult{Ok: true, Applied: model}, nil
}

// CloseAgent closes an agent. Close is the SECOND ending verb. The process is gone; an
// `agent_endings` row is written, row and history stay, and only `reap` deletes. An agent that had
// already ended, or whose row the reaper already deleted, is left as it is and nothing is
// published twice: closing what is gone is a no-op, never an error.
func CloseAgent(ctx context.Context, state *server.DaemonState, params wire.AgentClosedParams) (wire.AgentClosedResult, error) {
	db := state.Store.Get()
	key := params.Key
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return wire.AgentClosedResult{}, err
	}
	// Closing ends its panes here too, even for an agent that had already stopped: a pane
	// following an agent on another host would otherwise wait on a screen that never comes.
	name := key
	if view != nil {
		name = view.Name
	}
	state.Hosts.EndScreen(key, fmt.Sprintf("%s was closed", name))
	if view == nil || view.EndedAt != nil {
		return wire.AgentClosedResult{Outcome: orchd.Gone}, nil
	}
	// The status row is the boundary: a state it does not carry, or one orch
	// does not know, means the agent had already left.
	entry, err := presence.PresenceEntry(ctx, db, key)
	if err != nil {
		return wire.AgentClosedResult{}, err
	}
	oldState := orchd.AgentState("exited")
	if entry != nil && entry.Status != nil && agentstate.IsAgentState(entry.Status.State) {
		oldState = agentstate.AgentStateFrom(entry.Status.State)
	}
	var closedBy *string
	if params.Actor != nil {
		actorView, err := db.AgentView(ctx, *params.Actor)
		if err != nil {
			return wire.AgentClosedResult{}, err
		}
		if actorView != nil {
			closedBy = params.Actor
		}
	}
	if err := db.EndAgent(ctx, key, time.Now().UnixMilli(), closedBy); err != nil {
		return wire.AgentClosedResult{}, err
	}
	// The event is the TypeScript notify object, published as the notify union the server carries.
	event, err := json.Marshal(map[string]any{
		"type":     "closed",
		"key":      key,
		"host":     view.Environment.Host,
		"space":    view.Environment.Space,
		"agent":    view.Name,
		"name":     view.Name,
		"tab":      nil,
		"model":    nil,
		"oldState": oldState,
		"newState": "closed",
		"ts":       time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	})
	if err != nil {
		return wire.AgentClosedResult{}, err
	}
	var notification types.NotifyEvent
	if err := json.Unmarshal(event, &notification); err != nil {
		return wire.AgentClosedResult{}, err
	}
	server.PublishFromOrchd(state, notification)
	return wire.AgentClosedResult{Outcome: orchd.Signalled}, nil
}

// ClearSession gives an agent a clean session where it runs, and answers once it is back and
// idle. Ruled on here; an agent on a linked host is cleared by that host's orchd, which waits on
// its own agent.
func ClearSession(ctx context.Context, state *server.DaemonState, params wire.ClearSessionParams) (wire.ClearSessionResult, error) {
	target := params.Target
	governance := orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
	if err := GovernWrite(ctx, state, target, governance, types.LogContext{}); err != nil {
		return wire.ClearSessionResult{}, err
	}
	return AtAgentHost(ctx, state, target, AgentHostActs[wire.ClearSessionResult]{
		Here: func(_ context.Context, agent types.HereAgent) (wire.ClearSessionResult, error) {
			return ClearHere(ctx, state, agent)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (wire.ClearSessionResult, error) {
			var drive orchd.PeerDrive
			if err := drive.FromPeerDrive4(orchd.PeerDrive4{Action: orchd.PeerDrive4ActionClear, Actor: params.Actor, Key: target}); err != nil {
				return wire.ClearSessionResult{}, err
			}
			answer, err := DriveOnHost(ctx, state, hostLink, drive)
			if err != nil {
				return wire.ClearSessionResult{}, err
			}
			cleared, err := answer.AsClear()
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

// ClearHere clears the session of an agent this orchd runs, ruled on already: the harness that
// comes back claims the row afresh, so the old claim goes first. Answers once the agent reports
// idle from a status newer than the clear; a stale idle is the old session answering for the new one.
func ClearHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent) (wire.ClearSessionResult, error) {
	db := state.Store.Get()
	key := string(agent.ID)
	name := key
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return wire.ClearSessionResult{}, err
	}
	if view != nil {
		name = view.Name
	}
	before, err := db.SelectAgentStatus(ctx, key)
	if err != nil {
		return wire.ClearSessionResult{}, err
	}
	// A session mid-turn queues the clear behind its turn, so the wait below would only time out.
	if before != nil && before.State == "working" {
		return wire.ClearSessionResult{}, fmt.Errorf("%s is mid-turn (working), so its session cannot be cleared. %s", name, abortHint(name))
	}
	sentAt := time.Now().UnixMilli()
	if err := db.ReclaimAgent(ctx, key); err != nil {
		return wire.ClearSessionResult{}, err
	}
	if _, err := ApplyVerb(ctx, state, agent, types.LifecycleVerbReset); err != nil {
		return wire.ClearSessionResult{}, err
	}
	current, err := state.Services.Settings.Current()
	if err != nil {
		return wire.ClearSessionResult{}, err
	}
	readyMs, pollMs := current.Timeouts.ResetReadyMS, current.Timeouts.ResetPollMS
	idleAfterClear := func() (bool, error) {
		status, err := db.SelectAgentStatus(ctx, key)
		if err != nil {
			return false, err
		}
		return status != nil &&
			(before == nil || status.UpdatedAt > before.UpdatedAt) &&
			status.UpdatedAt >= float64(sentAt-pollMs) &&
			status.State == "idle", nil
	}
	ready, err := retry.RetryingAsync("await idle after clear", idleAfterClear, types.RetryPolicy{Attempts: int64(math.Ceil(float64(readyMs) / float64(pollMs))), DelayMs: pollMs, Backoff: 1}, retry.Options[bool]{RetryOnResult: func(idle bool) bool { return !idle }})
	if err != nil {
		return wire.ClearSessionResult{}, err
	}
	if !ready {
		last := "unknown"
		status, err := db.SelectAgentStatus(ctx, key)
		if err != nil {
			return wire.ClearSessionResult{}, err
		}
		if status != nil {
			last = string(status.State)
		}
		return wire.ClearSessionResult{}, fmt.Errorf("Reset %s failed: it did not become ready within %ds; its last state is %s. %s", name, int64(math.Round(float64(readyMs)/msPerSecond)), last, abortHint(name))
	}
	return wire.ClearSessionResult{Ok: true}, nil
}

// VerbApplied is a lifecycle verb that went through.
type VerbApplied struct {
	Ok   bool
	Verb types.LifecycleVerb
}

// ApplyVerb applies a lifecycle verb to an agent this orchd runs, ruled on already.
func ApplyVerb(ctx context.Context, state *server.DaemonState, agent types.HereAgent, verb types.LifecycleVerb) (VerbApplied, error) {
	settings, err := server.AgentSettings(ctx, state, string(agent.ID))
	if err != nil {
		return VerbApplied{}, err
	}
	outcome, err := dispatch.DeliverControl(ctx, state.Directory, state.Store.Get(), state.PackageRoot(), settings, state.Services.Models, agent, types.ControlLifecycle{Verb: verb}, time.Now, run.Exec)
	if err != nil {
		return VerbApplied{}, err
	}
	// A boundary answer is the refusal itself: waiting on a verb never sent only times out.
	if refusal, answered := outcome.(types.ControlBoundaryAnswerOutcome); answered {
		return VerbApplied{}, fmt.Errorf("cannot %s %s: %s", verb, string(agent.ID), refusal.Text)
	}
	return VerbApplied{Ok: true, Verb: verb}, nil
}

// Reclaim lets an agent's row be claimed afresh, and records the relaunch it is about to make.
func Reclaim(ctx context.Context, db *store.Store, params wire.ReclaimParams) (wire.ReclaimResult, error) {
	if err := db.ReclaimAgent(ctx, params.Target); err != nil {
		return wire.ReclaimResult{}, err
	}
	if relaunch := params.Relaunch; relaunch != nil {
		now := time.Now().UnixMilli()
		if err := db.SetHarness(ctx, params.Target, relaunch.HarnessId, now); err != nil {
			return wire.ReclaimResult{}, err
		}
		if err := db.SetExtension(ctx, params.Target, now, relaunch.Extension); err != nil {
			return wire.ReclaimResult{}, err
		}
		thinking := string(relaunch.Thinking)
		if err := db.SetTuning(ctx, params.Target, now, types.TuningValues{Model: relaunch.Model, Thinking: &thinking}); err != nil {
			return wire.ReclaimResult{}, err
		}
	}
	return wire.ReclaimResult{Ok: true}, nil
}

// MoveHandle records that the pane moved; the agent did not become a different agent. The handle
// is an interval on its own axis, so the old one closes and a new one opens.
func MoveHandle(ctx context.Context, db *store.Store, params wire.SetHandleParams) (wire.SetHandleResult, error) {
	view, err := db.AgentView(ctx, params.Target)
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
	if err := db.SetHandle(ctx, agent, time.Now().UnixMilli(), params.Handle); err != nil {
		return wire.SetHandleResult{}, err
	}
	return wire.SetHandleResult{Ok: true}, nil
}

// changeQuestion runs one change to an agent's question and tells the waiters.
func changeQuestion(ctx context.Context, db *store.Store, waiters *server.QuestionWaiters, agentID string, change func() error) error {
	agent, err := db.AgentByID(ctx, agentID)
	if err != nil {
		return err
	}
	if agent == nil {
		return fmt.Errorf("question agent %s does not exist", agentID)
	}
	if err := change(); err != nil {
		return err
	}
	waiters.QuestionsChanged(agentID)
	return nil
}

// RecordAgentQuestion records the question an agent asks.
func RecordAgentQuestion(ctx context.Context, db *store.Store, waiters *server.QuestionWaiters, params wire.QuestionParams) (wire.QuestionResult, error) {
	var options []orchd.QuestionOption
	if params.Options != nil {
		options = *params.Options
	}
	err := changeQuestion(ctx, db, waiters, params.AgentId, func() error {
		return db.RecordQuestion(ctx, store.QuestionInput{ID: params.QuestionId, AgentID: params.AgentId, Question: params.Question, AskedAt: int64(params.AskedAt), Options: options}, true)
	})
	if err != nil {
		return wire.QuestionResult{}, err
	}
	return wire.QuestionResult{Ok: true}, nil
}

// DropAgentQuestion drops a question an agent asked.
func DropAgentQuestion(ctx context.Context, db *store.Store, waiters *server.QuestionWaiters, params wire.DropQuestionParams) (wire.DropQuestionResult, error) {
	err := changeQuestion(ctx, db, waiters, params.AgentID, func() error {
		return db.DropQuestion(ctx, params.QuestionID, time.Now().UnixMilli())
	})
	if err != nil {
		return wire.DropQuestionResult{}, err
	}
	return wire.DropQuestionResult{Ok: true}, nil
}

// AwaitAnswer holds one request open until its question settles or the caller's wait elapses.
func AwaitAnswer(ctx context.Context, db *store.Store, waiters *server.QuestionWaiters, params wire.AwaitAnswerParams) (wire.AwaitAnswerResult, error) {
	deadline := time.Now().Add(time.Duration(params.WaitMs) * time.Millisecond)
	for {
		row, err := db.QuestionByID(ctx, params.QuestionID)
		if err != nil {
			return wire.AwaitAnswerResult{}, err
		}
		if row == nil || row.AgentID != params.AgentID {
			return wire.AwaitAnswerResult{}, fmt.Errorf("question %s is not a question of %s", params.QuestionID, params.AgentID)
		}
		if row.AnsweredAt != nil {
			if row.Answer == nil {
				var dropped orchd.AwaitAnswerResult
				err := dropped.FromAwaitAnswerResult1(orchd.AwaitAnswerResult1{State: orchd.Dropped})
				return dropped, err
			}
			options, err := db.QuestionOptionsOf(ctx, row.ID)
			if err != nil {
				return wire.AwaitAnswerResult{}, err
			}
			var optionID *string
			for _, option := range options {
				if option.Label == *row.Answer {
					id := option.Id
					optionID = &id
					break
				}
			}
			var answered orchd.AwaitAnswerResult
			err = answered.FromAwaitAnswerResult0(orchd.AwaitAnswerResult0{State: orchd.Answered, Answer: *row.Answer, OptionId: optionID})
			return answered, err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			var pending orchd.AwaitAnswerResult
			err := pending.FromAwaitAnswerResult2(orchd.AwaitAnswerResult2{State: orchd.Pending})
			return pending, err
		}
		if err := waiters.NextQuestionChange(ctx, params.AgentID, remaining); err != nil {
			return wire.AwaitAnswerResult{}, err
		}
	}
}

// questionVisibleTo is what an operator sees, every question; anyone else sees only the agents it holds.
func questionVisibleTo(ctx context.Context, db *store.Store, credential orchd.Caller) (func(agentID string) (bool, error), error) {
	kind, err := authority.CallerKindOf(ctx, db, credential)
	if err != nil {
		return nil, err
	}
	if kind == types.CallerKindOperator {
		return func(string) (bool, error) { return true, nil }, nil
	}
	self, err := identity.SelfIdentityOf(ctx, db, credential)
	if err != nil {
		return nil, err
	}
	if self == nil {
		return func(string) (bool, error) { return false, nil }, nil
	}
	caller := self.ID
	return func(agentID string) (bool, error) { return db.HoldsLease(ctx, agentID, caller) }, nil
}

// QuestionView is one pending question as every reader sees it, from the store of the host its
// agent runs on.
func QuestionView(ctx context.Context, db *store.Store, row store.PendingQuestionRow) (orchd.PendingQuestion, error) {
	agent, err := db.AgentByID(ctx, row.AgentID)
	if err != nil {
		return orchd.PendingQuestion{}, err
	}
	var name *string
	if agent != nil {
		name = &agent.Name
	}
	host, err := server.HeldAgentHost(ctx, db, row.AgentID)
	if err != nil {
		return orchd.PendingQuestion{}, err
	}
	space, err := identity.SpaceOfAgent(ctx, db, row.AgentID)
	if err != nil {
		return orchd.PendingQuestion{}, err
	}
	return orchd.PendingQuestion{
		QuestionId: row.ID,
		AgentId:    row.AgentID,
		Key:        row.AgentID,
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

// HostAnswer is what one linked host answered.
type HostAnswer[T any] struct {
	Host   string
	Answer T
}

// HostUnreachable is why one linked host gave no answer.
type HostUnreachable struct {
	Host   string
	Reason string
}

// LinkedAnswers is what each linked host answered, and why each other host gave no answer.
type LinkedAnswers[T any] struct {
	Answers     []HostAnswer[T]
	Unreachable []HostUnreachable
}

// AskLinkedHosts asks each linked host running this host's agents with `ask`, all at once. A host
// whose ask fails is unreachable.
func AskLinkedHosts[T any](ctx context.Context, state *server.DaemonState, ask func(ctx context.Context, host store.LinkedHost) (T, error)) (LinkedAnswers[T], error) {
	asked, err := linkedHostsRunningAgents(ctx, state)
	if err != nil {
		return LinkedAnswers[T]{}, err
	}
	answers := make([]*HostAnswer[T], len(asked))
	failures := make([]*HostUnreachable, len(asked))
	var group sync.WaitGroup
	for index, host := range asked {
		group.Add(1)
		go func() {
			defer group.Done()
			answer, err := ask(ctx, host)
			if err != nil {
				failures[index] = &HostUnreachable{Host: host.Name, Reason: err.Error()}
				return
			}
			answers[index] = &HostAnswer[T]{Host: host.Name, Answer: answer}
		}()
	}
	group.Wait()
	result := LinkedAnswers[T]{Answers: []HostAnswer[T]{}, Unreachable: []HostUnreachable{}}
	for index := range asked {
		if answers[index] != nil {
			result.Answers = append(result.Answers, *answers[index])
		}
		if failures[index] != nil {
			result.Unreachable = append(result.Unreachable, *failures[index])
		}
	}
	return result, nil
}

// linkedQuestions is the questions the agents on each linked host are asking, asked of that
// host's orchd: a question stays in the store of the host its agent runs on. A host that does not
// answer costs its questions only; the miss is logged.
func linkedQuestions(ctx context.Context, state *server.DaemonState) ([]orchd.PendingQuestion, error) {
	linked, err := AskLinkedHosts(ctx, state, func(ctx context.Context, host store.LinkedHost) ([]orchd.PendingQuestion, error) {
		hostLink, err := state.Hosts.Link(host.Name)
		if err != nil {
			return nil, err
		}
		answer, err := link.Deliver[wire.PeerQuestionsResult](ctx, hostLink, "peer-questions", wire.PeerQuestionsParams{}, 0)
		if err != nil {
			return nil, err
		}
		return answer.Questions, nil
	})
	if err != nil {
		return nil, err
	}
	for _, missed := range linked.Unreachable {
		state.Services.Logger.Warn("questions.host-unanswered", logFields(map[string]any{"host": missed.Host, "error": missed.Reason}), nil)
	}
	questions := []orchd.PendingQuestion{}
	for _, answer := range linked.Answers {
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
		view, err := QuestionView(ctx, db, row)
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
		ok, err := visible(view.AgentId)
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
