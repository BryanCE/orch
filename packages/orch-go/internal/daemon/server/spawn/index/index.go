// Package index is `spawn` and `tile`, done by orchd. The caller's plexer runs on this machine, so
// orchd admits the launch, places it in that plexer (or launches headless, or on a linked host),
// makes each agent's worktree, and launches every agent. The CLI waits for them to come up and reports.
package index

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/project"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/tabs"
	grantsregistry "github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// spawnResult is the answer to `spawn`.
type spawnResult = wire.SpawnResult

// SpawnedFleet is a launch that placed its agents.
type SpawnedFleet = orchd.SpawnResultSpawned

// spawnedAgent is one agent a launch placed.
type spawnedAgent = orchd.SpawnedAgent

// Deps is what a spawn reads from the machine: the process it starts worktrees with, and the
// installed package directory the viewer panes run orch from.
type Deps struct {
	Process spawn.Process
	Runner  run.Runner
	// OrchRoot is the installed package directory.
	OrchRoot string
}

// callerProject is the directory the caller spawns into from cwd, and that project's settings.
func callerProject(ctx context.Context, state *server.DaemonState, caller orchd.Optional[string], cwd string) (string, types.ProjectSettings, error) {
	directory, err := project.ProjectDirectory(ctx, state.Store.Get(), caller, cwd)
	if err != nil {
		return "", types.ProjectSettings{}, err
	}
	settings, err := state.Services.SettingsFor(orchd.Some(directory))
	return directory, settings, err
}

// daemonContext is what server code needs to reach orchd or a plexer.
func daemonContext(state *server.DaemonState) types.DaemonContext {
	return types.DaemonContext{OrchDir: state.Directory, Settings: state.Services.Settings, Logger: state.Services.Logger, Now: state.Clock}
}

// guardOf returns the grant system for the global file's grant settings, as this orchd runs it.
func guardOf(state *server.DaemonState, deps Deps) func(ctx context.Context, grants types.GrantSettings) (types.Guard, error) {
	return func(ctx context.Context, grants types.GrantSettings) (types.Guard, error) {
		runner := deps.Runner
		if runner == nil {
			runner = run.Exec
		}
		return grantsregistry.GuardOf(ctx, state.Directory, state.Store.Get(), grants, state.Clock, os.Getenv, os.Environ(), deps.OrchRoot, runtime.GOOS, runtime.GOARCH, runner)
	}
}

// noEnvironmentRole answers a launch whose environment lacks the role it needs. That is an answer,
// never a throw.
func noEnvironmentRole(text string) (spawnResult, error) {
	result := spawnResult{}
	if err := result.FromEnvironmentAnswer(orchd.TileResultAnswer{
		Outcome: "answer", Reason: "no-environment-role", Text: text,
	}); err != nil {
		return spawnResult{}, err
	}
	return result, nil
}

// spawner returns who asked, from the credential the CLI sent. A launch from no caller is refused.
func spawner(ctx context.Context, state *server.DaemonState, caller *orchd.Caller) (admission.CallerSelf, error) {
	if caller == nil {
		return admission.CallerSelf{}, refusal.NewSpawnRefusalError("a spawn names its caller; this request carried no credential")
	}
	return self.CallerSelf(ctx, state.Store.Get(), state.Presence, self.CallerSelfParams{Caller: *caller})
}

// callerEnvironment returns the caller's recorded place: every spawn starts from where the caller is.
func callerEnvironment(caller admission.CallerSelf) (agentEnvironment, error) {
	if caller.View == nil {
		id := ""
		if caller.Id != nil {
			id = *caller.Id
		}
		return agentEnvironment{}, refusal.NewSpawnRefusalError("spawner " + id + " has no agent row")
	}
	return caller.View.Environment, nil
}

// harnessTraits returns what the CLI needs to know of a harness after a launch in form. An agent
// whose session orchd holds, including one whose terminal program attaches to it, is up when that
// session's link attaches.
func harnessTraits(adapter types.AgentAdapter, form orchd.Optional[types.FormId], extension types.ExtensionRole) orchd.HarnessTraits {
	linked := extension.Bridge != nil
	if !linked && form.Set {
		linked = types.FormSessionOwner(form.Value) == "orchd" || (types.FormStdio(form.Value) == types.StdioKindTerminal && server.TerminalAttach(adapter) != nil)
	}
	var startup *orchd.StartupSignal
	if linked {
		value := orchd.StartupSignal("bridge")
		startup = &value
	} else if extension.Hooks != nil {
		for _, report := range extension.Hooks.Reports {
			if report == types.HookReportStart {
				value := orchd.StartupSignal("start")
				startup = &value
				break
			}
		}
	}
	return orchd.HarnessTraits{Id: orchd.AdapterId(adapter.Id), Startup: startup, TakesModel: shared.TakesModel(adapter, extension)}
}

// planFor returns the plan an agent launched from. A claimed name is the planned name.
func planFor(settings spawn.SpawnSettings, name string) (spawn.SpawnAgentPlan, error) {
	for _, candidate := range settings.Agents {
		if candidate.Name == name {
			return candidate, nil
		}
	}
	return spawn.SpawnAgentPlan{}, fmt.Errorf("missing spawn plan for %s", name)
}

// spawned returns a created agent, with the tuning its plan launched it on.
func spawned(settings spawn.SpawnSettings, agent orchd.SpawnCreatedAgent) (spawnedAgent, error) {
	plan, err := planFor(settings, agent.Name)
	if err != nil {
		return spawnedAgent{}, err
	}
	return spawnedAgent{
		Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Cwd: agent.Cwd, Branch: orchd.OfPointer(agent.Branch),
		Harness: plan.Adapter, Model: plan.Model, Thinking: orchd.ThinkingLevel(plan.Thinking),
	}, nil
}

// resultFields are what a launch reports beyond its created agents.
type spawnPane = orchd.SpawnedPane

// agentEnvironment is where an agent runs: its plexer, place, worktree, branch and host, as an agent
// view carries it.
type agentEnvironment = orchd.AgentEnvironment

type tileLayoutPlace = orchd.TabLayoutPlace

type resultFields struct {
	headless bool
	tab      orchd.Optional[string]
	panes    map[string]string
	notes    spawn.SpawnNotes
}

// spawnedResult is the spawn's answer: the agents that started and what the CLI needs to watch them come up.
func spawnedResult(ctx context.Context, state *server.DaemonState, settings spawn.SpawnSettings, created []orchd.SpawnCreatedAgent, fields resultFields) (spawnResult, error) {
	// One form and one extension per harness in a spawn: `--form` names one form for every agent,
	// else each harness's default, and one settings file names the extension.
	type launchOf struct {
		form orchd.Optional[orchd.FormId]
		key  string
	}
	order := []types.AdapterId{}
	launches := make(map[types.AdapterId]launchOf)
	for _, agent := range created {
		plan, err := planFor(settings, agent.Name)
		if err != nil {
			return spawnResult{}, err
		}
		form := plan.Form
		if !form.Set {
			form = plan.RequestedForm
		}
		if _, seen := launches[plan.Adapter]; !seen {
			order = append(order, plan.Adapter)
		}
		launches[plan.Adapter] = launchOf{form: form, key: agent.Key}
	}
	harnesses := make([]orchd.HarnessTraits, 0, len(order))
	for _, id := range order {
		launched := launches[id]
		adapter, err := admission.ResolveAdapterOrDie(string(id), state.PackageRoot(), state.Presence)
		if err != nil {
			return spawnResult{}, err
		}
		extension, err := state.Store.Get().AgentExtension(ctx, launched.key, adapter)
		if err != nil {
			return spawnResult{}, err
		}
		harnesses = append(harnesses, harnessTraits(adapter, launched.form, extension))
	}
	agents := make([]spawnedAgent, 0, len(created))
	for _, agent := range created {
		entry, err := spawned(settings, agent)
		if err != nil {
			return spawnResult{}, err
		}
		agents = append(agents, entry)
	}
	panes := make([]spawnPane, 0, len(fields.panes))
	for _, agent := range created {
		if handle, ok := fields.panes[agent.Key]; ok {
			panes = append(panes, spawnPane{Key: agent.Key, Handle: handle})
		}
	}
	var host *string
	if settings.Host != nil {
		name := settings.Host.Name
		host = &name
	}
	spawned := SpawnedFleet{
		Outcome: "spawned", Backend: settings.Backend, Headless: fields.headless,
		Host: host, Tab: fields.tab.Pointer(), Requested: int64(len(settings.Agents)),
		Agents: agents, Panes: panes, Harnesses: harnesses, Notes: []string(fields.notes),
	}
	var result spawnResult
	if err := result.FromSpawned(spawned); err != nil {
		return spawnResult{}, err
	}
	return result, nil
}

// assertWorkUpFront refuses a headless agent here with no prompt: it has no TTY to idle on, it runs
// its prompt and exits, so work dispatched after launch would arrive at a dead process. An agent on a
// linked host runs in a PTY that host's orchd holds, and idles there waiting for a dispatch like any other.
func assertWorkUpFront(settings spawn.SpawnSettings) error {
	if settings.Host != nil {
		return nil
	}
	for _, agent := range settings.Agents {
		if agent.Form.Set && types.FormStdio(agent.Form.Value) == types.StdioKindNone && (!agent.Prompt.Set || strings.TrimSpace(agent.Prompt.Value) == "") {
			return refusal.NewSpawnRefusalError("a " + settings.Backend + " spawn needs its work up front: pass --prompt \"<text>\" or --file <path> (a headless agent runs it and exits)")
		}
	}
	return nil
}

// firstWork returns the agent's first prompt and the worker header it goes out under. An agent
// spawned with no work idles until its first dispatch.
func firstWork(plan spawn.SpawnAgentPlan, context orchd.WorkerCallerContext) (orchd.Optional[string], *orchd.WorkerRequest) {
	if !plan.Prompt.Set || strings.TrimSpace(plan.Prompt.Value) == "" {
		return orchd.Optional[string]{}, nil
	}
	harness := plan.Adapter
	return plan.Prompt, &orchd.WorkerRequest{Harness: &harness, Context: context}
}

// assertHeadlessCapacity rules on capacity. A host's total is its own: agents bound for a linked
// host are counted and ruled on there.
func assertHeadlessCapacity(settingsFile types.OrchSettings, settings spawn.SpawnSettings, space orchd.Optional[string], fleet admission.LiveFleet) error {
	count := int64(len(settings.Agents))
	if settings.Host == nil {
		return admission.AssertSpawnCapacity(settingsFile, space, count, fleet.Views, fleet.Presence)
	}
	return admission.AssertSpaceCapacity(settingsFile, space, count, fleet.Views, fleet.Presence)
}

// fleetSettings is the part of a spawn's settings the admission checks read.
func fleetSettings(settings spawn.SpawnSettings) types.OrchSettings {
	return types.OrchSettings{Fleet: settings.Fleet}
}

// admit loads the live fleet and applies the spawn policy.
func admit(ctx context.Context, db *store.Store, book *presence.Book, settingsFile types.OrchSettings, space orchd.Optional[string], count int64, callerID orchd.Optional[string]) (admission.LiveFleet, error) {
	fleet, err := admission.LiveFleetOf(ctx, db, book)
	if err != nil {
		return admission.LiveFleet{}, err
	}
	if err := admission.AssertSpawnPolicy(settingsFile, space, count, fleet.Views, fleet.Presence, callerID); err != nil {
		return admission.LiveFleet{}, err
	}
	return fleet, nil
}

// claimNames claims each planned agent name in the fleet's space.
func claimNames(fleet admission.LiveFleet, agents []spawn.SpawnAgentPlan, space orchd.Optional[string]) ([]string, error) {
	names := make([]string, len(agents))
	for index, agent := range agents {
		names[index] = agent.Name
	}
	return admission.ClaimSpawnNames(fleet.Views, fleet.Presence, names, space)
}

// executeHeadlessSpawn launches headless agents. Headless agents run their prompt and exit. An agent
// in a process orchd holds, on a linked host or here, is shown in a pane of the caller's own plexer.
func executeHeadlessSpawn(ctx context.Context, state *server.DaemonState, deps Deps, params wire.SpawnParams, caller admission.CallerSelf, settings spawn.SpawnSettings, environment agentEnvironment, notes *spawn.SpawnNotes) (spawnResult, error) {
	db := state.Store.Get()
	services := state.Services
	directory, project0, err := callerProject(ctx, state, orchd.OfPointer(caller.Id), settings.Cwd)
	if err != nil {
		return spawnResult{}, err
	}
	settingsFile := project0.Settings
	if err := assertWorkUpFront(settings); err != nil {
		return spawnResult{}, err
	}
	// Headless agents have no placement environment; without an explicit space, use NULL rather
	// than inventing a space that the caller's environment does not belong to.
	space := settings.Space
	fleet, err := admit(ctx, db, state.Presence, settingsFile, space, int64(len(settings.Agents)), orchd.OfPointer(caller.Id))
	if err != nil {
		return spawnResult{}, err
	}
	if err := assertHeadlessCapacity(settingsFile, settings, space, fleet); err != nil {
		return spawnResult{}, err
	}
	maySpawn := placement.MaySpawnBelow(caller.Depth, settingsFile.Fleet.MaxDepth)
	viewers, err := spawn.PlanViewers(ctx, spawn.ViewerPlanRequest{Services: services, Backends: state.Backends, Store: db, Settings: settings, Environment: environment, Actor: orchd.OfPointer(caller.Id), Guard: guardOf(state, deps)})
	if err != nil {
		return spawnResult{}, err
	}
	created := []orchd.SpawnCreatedAgent{}
	names, err := claimNames(fleet, settings.Agents, space)
	if err != nil {
		return spawnResult{}, err
	}
	for _, name := range names {
		plan, err := planFor(settings, name)
		if err != nil {
			return spawnResult{}, err
		}
		// On another host, --dir names a directory there: nothing here is made or trusted for it.
		cwd, worktree := settings.Cwd, (*types.AgentWorktree)(nil)
		if plan.Form.Set {
			adapter, err := admission.ResolveAdapterOrDie(string(plan.Adapter), state.PackageRoot(), state.Presence)
			if err != nil {
				return spawnResult{}, err
			}
			workspace, err := spawn.PrepareWorkspace(deps.Process, settings.Cwd, settings.Worktree, name, adapter)
			if err != nil {
				return spawnResult{}, err
			}
			cwd, worktree = workspace.Cwd, workspace.Worktree
		}
		launched, err := launchHeadless(ctx, state, params, caller, settings, plan, name, cwd, directory, worktree, maySpawn)
		if err != nil {
			// Stop asking for more, but report the agents already launched: a caller told only
			// "failed" retries the whole spawn and ends up with a duplicate fleet.
			message := err.Error()
			spawn.DiscardUnusedWorkspace(deps.Process, services.Logger, settings.Worktree, worktree)
			services.Logger.Error("spawn.failed", orchlog.Text("backend", settings.Backend), orchlog.Text("name", name), orchlog.Text("error", message))
			notes.Push(settings.Backend + " spawn failed for " + name + ": " + message)
			break
		}
		created = append(created, launched)
	}
	panes := map[string]string{}
	if viewers != nil {
		host, err := spawn.ViewerHost(settings)
		if err != nil {
			return spawnResult{}, err
		}
		shown := []orchd.SpawnCreatedAgent{}
		for _, agent := range created {
			plan, err := planFor(settings, agent.Name)
			if err != nil {
				return spawnResult{}, err
			}
			if spawn.NeedsViewer(plan) {
				shown = append(shown, agent)
			}
		}
		panes = spawn.OpenViewers(ctx, *viewers, spawn.ViewerContext{OrchDir: state.Directory, Logger: services.Logger, Cwd: environment.Cwd, Notes: notes}, host, shown)
	}
	return spawnedResult(ctx, state, settings, created, resultFields{headless: true, panes: panes, notes: *notes})
}

// launchHeadless launches one headless agent through the lifecycle handler.
func launchHeadless(ctx context.Context, state *server.DaemonState, params wire.SpawnParams, caller admission.CallerSelf, settings spawn.SpawnSettings, plan spawn.SpawnAgentPlan, name, cwd, projectDir string, worktree *types.AgentWorktree, maySpawn bool) (orchd.SpawnCreatedAgent, error) {
	// ONE key per agent, minted before launch and passed as the launch credential.
	key, err := shared.MintAgentId()
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	form := plan.Form
	if settings.Host != nil {
		form = plan.RequestedForm
	}
	var wireForm *orchd.FormId
	if form.Set {
		value := orchd.FormId(form.Value)
		wireForm = &value
	}
	var wireWorktree *orchd.AgentWorktree
	var branch *string
	if worktree != nil {
		value := orchd.AgentWorktree{
			Path: worktree.Path, Branch: worktree.Branch, Base: worktree.Base,
			Provider: worktree.Provider,
		}
		wireWorktree = &value
		branch = &worktree.Branch
	}
	repliable := caller.Id != nil
	workerContext := orchd.WorkerCallerContext{MaySpawn: maySpawn, Cwd: cwd, SpawnerRepliable: &repliable}
	if branch != nil {
		workerContext.WorktreeBranch = *branch
	}
	prompt, worker := firstWork(plan, workerContext)
	role := orchd.AgentRole("lead")
	if settings.Worker {
		role = orchd.AgentRole("worker")
	}
	var lane *string
	if settings.Lane.Set {
		value := string(settings.Lane.Value)
		lane = &value
	}
	request := wire.SpawnHeadlessParams{
		Form: wireForm,
		Key:  key,
		Name: name,
		// orchd launches the process, but the spawner is the caller.
		Spawner:  caller.Id,
		Worktree: wireWorktree,
		Adapter:  string(plan.Adapter),
		Model:    plan.Model,
		Thinking: orchd.ThinkingLevel(plan.Thinking),
		Prompt:   prompt.Pointer(),
		Worker:   worker,
		Cwd:      cwd,
		Project:  projectDir,
		ReadOnly: plan.ReadOnly,
		Role:     role,
		Lane:     lane,
		Actor:    params.Actor,
	}
	if settings.Host != nil {
		request.Host = settings.Host.Name
	}
	if _, err := handlers.SpawnHeadless(ctx, state, request, orchd.Optional[orchd.HostId]{}); err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	// A headless agent is placed nowhere, so its key is the handle every display uses.
	return orchd.SpawnCreatedAgent{Key: key, Handle: key, Name: name, Cwd: cwd, Branch: branch}, nil
}

// prepareAgents prepares each agent's launch, identity, worktree and environment before any place opens.
func prepareAgents(ctx context.Context, state *server.DaemonState, deps Deps, settings spawn.SpawnSettings, names []string, projectDir string) ([]types.PreparedAgent, error) {
	prepared := []types.PreparedAgent{}
	fail := func(err error) ([]types.PreparedAgent, error) {
		// No tab exists yet, so a fleet that cannot get all its worktrees leaves none behind.
		for _, item := range prepared {
			spawn.DiscardUnusedWorkspace(deps.Process, state.Services.Logger, settings.Worktree, item.Worktree)
		}
		return nil, err
	}
	for _, name := range names {
		agentPlan, err := planFor(settings, name)
		if err != nil {
			return fail(err)
		}
		plan, err := spawn.LocalAgentPlan(agentPlan)
		if err != nil {
			return fail(err)
		}
		adapter, err := admission.ResolveAdapterOrDie(string(plan.Adapter), state.PackageRoot(), state.Presence)
		if err != nil {
			return fail(err)
		}
		launched, err := launch.PrepareLaunch(ctx, state, launchRequest(adapter, projectDir, plan.Model, name, plan.ReadOnly, settings.Worker), refusal.NewSpawnRefusalError)
		if err != nil {
			return fail(err)
		}
		workspace, err := spawn.PrepareWorkspace(deps.Process, settings.Cwd, settings.Worktree, name, adapter)
		if err != nil {
			return fail(err)
		}
		key, err := shared.MintAgentId()
		if err != nil {
			spawn.DiscardUnusedWorkspace(deps.Process, state.Services.Logger, settings.Worktree, workspace.Worktree)
			return fail(err)
		}
		form := plan.Form
		env := spawn.SpawnEnv(state.Directory, key, adapter, &form, launched)
		prepared = append(prepared, types.PreparedAgent{Name: name, Cwd: workspace.Cwd, Key: key, Launch: launched, Env: env, Worktree: workspace.Worktree})
	}
	return prepared, nil
}

// launchRequest builds the request a launch is prepared from.
func launchRequest(adapter types.AgentAdapter, projectDir, model, name string, readOnly *types.ReadOnly, worker bool) types.LaunchRequest {
	return types.LaunchRequest{Adapter: adapter, Project: projectDir, Model: orchd.Some(model), Name: name, ReadOnly: readOnly, Worker: worker}
}

// createSpawnGroup creates the group and hands its root place to the first prepared agent.
func createSpawnGroup(ctx context.Context, groupHome types.GroupHomeRole[types.BackendHandle], workspace orchd.Optional[string], label string, prepared []types.PreparedAgent) (orchd.BackendGroup, error) {
	root := &prepared[0]
	created, err := groupHome.Create(ctx, types.CreateGroupRequest{Workspace: workspace, Cwd: root.Cwd, Label: orchd.Some(label), Env: root.Env})
	if err != nil {
		return orchd.BackendGroup{}, refusal.NewSpawnRefusalError("group create failed: " + err.Error())
	}
	handle := created.RootHandle
	root.Handle = &handle
	return created.Group, nil
}

// groupPlace is where the remaining agents of a fleet land.
type groupPlace struct {
	groupID    string
	workspace  orchd.Optional[string]
	firstSplit types.TileFirstSplit
}

// recordFailure reports one failed spawn step and adds its note and failure text.
// recordFailure records one agent's failed step: log gets its name and error, the notes a warning
// that the step named noted failed, and failures the line that the step named failed failed.
func recordFailure(log func(fields ...types.LogField), name string, err error, noted, failed string, notes *spawn.SpawnNotes, failures *[]string) {
	message := err.Error()
	log(orchlog.Text("name", name), orchlog.Text("error", message))
	notes.Push("warning: could not " + noted + " " + name + ": " + message)
	*failures = append(*failures, "could not "+failed+" "+name+": "+message)
}

// placeRemainingAgents places every prepared agent after the first, which already holds the group's
// root. A place that fails to open costs that agent, never the group. It returns each failure.
func placeRemainingAgents(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], prepared []types.PreparedAgent, place groupPlace, notes *spawn.SpawnNotes) []string {
	failures := []string{}
	for index := 1; index < len(prepared); index++ {
		item := &prepared[index]
		handle, skipped, err := placeOne(ctx, backend, item, place)
		if err != nil {
			recordFailure(func(fields ...types.LogField) {
				state.Services.Logger.Warn("spawn.place-failed", fields...)
			}, item.Name, err, "place", "place", notes, &failures)
			item.Handle = nil
			continue
		}
		if skipped {
			continue
		}
		item.Handle = handle
	}
	return failures
}

// placeOne opens the place of one prepared agent. skipped is true when the backend has no layout role.
func placeOne(ctx context.Context, backend types.Backend[types.BackendHandle], item *types.PreparedAgent, place groupPlace) (*types.BackendHandle, bool, error) {
	role := backend.GroupLayout()
	if role == nil {
		return nil, true, nil
	}
	tile, err := backends.NextTilePlacement(ctx, *role, place.groupID, place.firstSplit)
	if err != nil {
		return nil, false, err
	}
	placement := backend.Placement()
	if placement == nil {
		return nil, false, errors.New("environment cannot place an agent")
	}
	group := place.groupID
	opened, err := (*placement).Open(ctx, types.PlacementRequest[types.BackendHandle]{Cwd: item.Cwd, Workspace: place.workspace, Group: orchd.Some(group), Split: orchd.Some(tile.Split), TargetHandle: tile.TargetHandle, Env: item.Env})
	if err != nil {
		return nil, false, err
	}
	handle := opened.Handle
	return &handle, false, nil
}

// launchContext is what launching into a seated group needs.
type launchContext struct {
	settings  spawn.SpawnSettings
	backend   types.Backend[types.BackendHandle]
	space     orchd.Optional[string]
	workspace orchd.Optional[string]
	groupID   string
	self      admission.CallerSelf
}

// launchPrepared launches an agent into every place that opened. A launch failure costs that agent;
// the caller rules on what an empty result means.
func launchPrepared(ctx context.Context, state *server.DaemonState, prepared []types.PreparedAgent, where launchContext, notes *spawn.SpawnNotes) ([]orchd.SpawnCreatedAgent, []string, error) {
	created := []orchd.SpawnCreatedAgent{}
	failures := []string{}
	for _, item := range prepared {
		if item.Handle == nil {
			continue
		}
		agentPlan, err := planFor(where.settings, item.Name)
		if err != nil {
			return nil, nil, err
		}
		plan, err := spawn.LocalAgentPlan(agentPlan)
		if err != nil {
			return nil, nil, err
		}
		agent, err := launchOne(ctx, state, item, plan, where)
		if err != nil {
			recordFailure(func(fields ...types.LogField) {
				state.Services.Logger.ForAgent(item.Key).Error("spawn.launch-failed", fields...)
			}, item.Name, err, "launch agent", "launch", notes, &failures)
			continue
		}
		created = append(created, agent)
	}
	return created, failures, nil
}

// launchOne launches one prepared agent into the place that opened for it.
func launchOne(ctx context.Context, state *server.DaemonState, item types.PreparedAgent, plan spawn.LocalSpawnAgentPlan, where launchContext) (orchd.SpawnCreatedAgent, error) {
	adapter, err := admission.ResolveAdapterOrDie(string(plan.Adapter), state.PackageRoot(), state.Presence)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	projectDir, err := project.ProjectDirectory(ctx, state.Store.Get(), orchd.OfPointer(where.self.Id), where.settings.Cwd)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	thinking := plan.Thinking
	group := where.groupID
	key := item.Key
	return spawn.SpawnOneIntoTab(ctx, state.Store.Get(), state.Presence, daemonContext(state), types.TabSpawnSpec{
		PrepareTerminal: server.TerminalPreparer(state),
		Backend:         where.backend, Adapter: adapter, AdapterId: plan.Adapter, Name: item.Name, Cwd: item.Cwd, Space: where.space, Workspace: where.workspace, Group: group,
		Project: projectDir,
		Form:    plan.Form, Model: plan.Model, Thinking: orchd.Some(thinking), Launch: item.Launch,
		Worktree: item.Worktree, Lane: where.settings.Lane,
		Spawner: orchd.OfPointer(where.self.Id), Owner: orchd.OfPointer(where.self.Id),
		IntoHandle: item.Handle, Key: orchd.Some(key), Env: item.Env,
	})
}

// placeSpawn decides where this spawn lands, and whether it fits there. orch's own grouping and the
// plexer's coordinate are never interchanged: capacity, names and the agent record are orch's; the
// group and placement requests take the coordinate.
func placeSpawn(ctx context.Context, state *server.DaemonState, settings spawn.SpawnSettings, backend types.Backend[types.BackendHandle], caller admission.CallerSelf, environment agentEnvironment, deps Deps) (types.SpawnPlacement, error) {
	db := state.Store.Get()
	_, projectSettings, err := callerProject(ctx, state, orchd.OfPointer(caller.Id), settings.Cwd)
	if err != nil {
		return types.SpawnPlacement{}, err
	}
	settingsFile := projectSettings.Settings
	space := settings.Space
	if !space.Set {
		space = orchd.OfPointer(caller.Space)
	}
	var packRoot orchd.Optional[string]
	if caller.View != nil {
		packRoot = orchd.Some(caller.View.RootAgentId)
	}
	placement, err := spawn.ResolveSpawnPlacement(ctx, db, types.SpawnPlacementRequest{
		Services: daemonContext(state), Backend: backend, Space: space,
		PackRootId:   packRoot,
		CallerPlexer: orchd.OfPointer(environment.Plexer),
		CallerHandle: orchd.OfPointer(environment.Handle),
		GrantNewHome: func() (types.GrantAction, error) {
			installed, err := state.Services.GlobalSettings()
			if err != nil {
				return types.GrantAction{}, err
			}
			guard, err := guardOf(state, deps)(ctx, installed.Grants)
			if err != nil {
				return types.GrantAction{}, err
			}
			return admission.AssertNewSpaceGranted(ctx, orchd.OfPointer(caller.Id), settings, backend, guard)
		},
	})
	if err != nil {
		return types.SpawnPlacement{}, err
	}
	fleet, err := admission.LiveFleetOf(ctx, db, state.Presence)
	if err != nil {
		return types.SpawnPlacement{}, err
	}
	// No space is NULL, never "": a sentinel string is a space name nobody created.
	if err := admission.AssertSpawnCapacity(settingsFile, placement.Space, int64(len(settings.Agents)), fleet.Views, fleet.Presence); err != nil {
		return types.SpawnPlacement{}, err
	}
	return placement, nil
}

// seatFleetInHome seats the fleet in the home it was owed: the root group takes the fleet's label and
// the first agent takes the root place, so the home opens with the fleet in it and no empty group
// beside it.
func seatFleetInHome(ctx context.Context, backend types.Backend[types.BackendHandle], groupHome types.GroupHomeRole[types.BackendHandle], home types.CreatedHome[types.BackendHandle], label string, prepared []types.PreparedAgent) (orchd.BackendGroup, error) {
	if err := groupHome.Rename(ctx, home.RootGroup, label); err != nil {
		return orchd.BackendGroup{}, err
	}
	handle := home.RootHandle
	prepared[0].Handle = &handle
	coordinate := home.Coordinate
	group, err := spawn.FindGroupInSpace(ctx, backend, orchd.Some(coordinate), home.RootGroup)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	if group == nil {
		return orchd.BackendGroup{}, refusal.NewSpawnRefusalError(fmt.Sprintf("%s opened home %s but does not list its root group %s", backend.ID(), home.Coordinate, home.RootGroup))
	}
	return *group, nil
}

// fleetSeat is what seating a fleet needs.
type fleetSeat struct {
	backend   types.Backend[types.BackendHandle]
	groupHome types.GroupHomeRole[types.BackendHandle]
	placement types.SpawnPlacement
	self      admission.CallerSelf
}

// seatFleet returns the group this fleet fills and the coordinate it sits at. A fleet owed a home
// opens one and takes its root group; any other fleet opens a group where placement put it.
func seatFleet(ctx context.Context, state *server.DaemonState, seat fleetSeat, settings spawn.SpawnSettings, label string, prepared []types.PreparedAgent) (orchd.BackendGroup, orchd.Optional[string], error) {
	if seat.placement.HomeToOpen == nil {
		group, err := createSpawnGroup(ctx, seat.groupHome, seat.placement.Workspace, label, prepared)
		return group, seat.placement.Workspace, err
	}
	home, err := spawn.OpenFleetHome(ctx, state, types.OpenFleetHomeRequest{
		Services: daemonContext(state), Backend: seat.backend, Home: *seat.placement.HomeToOpen, Cwd: prepared[0].Cwd, LabelDirectory: settings.Cwd, Env: prepared[0].Env, Actor: orchd.OfPointer(seat.self.Id),
	})
	if err != nil {
		return orchd.BackendGroup{}, orchd.Optional[string]{}, err
	}
	group, err := seatFleetInHome(ctx, seat.backend, seat.groupHome, home, label, prepared)
	coordinate := home.Coordinate
	return group, orchd.Some(coordinate), err
}

// spawnIntoNewTab opens a tab under label, seats the fleet in it, and launches every agent that got a place.
func spawnIntoNewTab(ctx context.Context, state *server.DaemonState, deps Deps, seat fleetSeat, settings spawn.SpawnSettings, label string, names []string, notes *spawn.SpawnNotes) (spawnResult, error) {
	if err := admission.AssertTabCapacity(fleetSettings(settings), label, 0, int64(len(names))); err != nil {
		return spawnResult{}, err
	}
	projectDir, err := project.ProjectDirectory(ctx, state.Store.Get(), orchd.OfPointer(seat.self.Id), settings.Cwd)
	if err != nil {
		return spawnResult{}, err
	}
	prepared, err := prepareAgents(ctx, state, deps, settings, names, projectDir)
	if err != nil {
		return spawnResult{}, err
	}
	group, workspace, err := seatFleet(ctx, state, seat, settings, label, prepared)
	if err != nil {
		return spawnResult{}, err
	}
	placeFailures := placeRemainingAgents(ctx, state, seat.backend, prepared, groupPlace{groupID: group.Id, workspace: workspace, firstSplit: settings.Tiling.FirstSplit}, notes)
	created, failures, err := launchPrepared(ctx, state, prepared, launchContext{settings: settings, backend: seat.backend, space: seat.placement.Space, workspace: workspace, groupID: group.Id, self: seat.self}, notes)
	if err != nil {
		return spawnResult{}, err
	}
	launched := map[string]bool{}
	for _, agent := range created {
		launched[agent.Key] = true
	}
	for _, item := range prepared {
		if !launched[item.Key] {
			spawn.DiscardUnusedWorkspace(deps.Process, state.Services.Logger, settings.Worktree, item.Worktree)
		}
	}
	if len(created) == 0 {
		refusalErr := refusal.NewSpawnRefusalError("all spawns failed: " + strings.Join(append(placeFailures, failures...), "; "))
		if err := seat.groupHome.Close(ctx, group.Id); err != nil {
			return spawnResult{}, errors.Join(refusalErr, fmt.Errorf("close empty spawn group: %w", err))
		}
		return spawnResult{}, refusalErr
	}
	tab := group.Label.Else(label).Value
	return spawnedResult(ctx, state, settings, created, resultFields{headless: false, tab: orchd.Some(tab), panes: map[string]string{}, notes: *notes})
}

// SpawnAgents is `spawn`: admit, place and launch the caller's agents.
func SpawnAgents(ctx context.Context, state *server.DaemonState, deps Deps, params wire.SpawnParams) (spawnResult, error) {
	db := state.Store.Get()
	services := state.Services
	caller, err := spawner(ctx, state, params.Caller)
	if err != nil {
		return spawnResult{}, err
	}
	_, projectSettings, err := callerProject(ctx, state, orchd.OfPointer(caller.Id), params.Cwd)
	if err != nil {
		return spawnResult{}, err
	}
	settingsFile := projectSettings.Settings
	for _, agent := range params.Agents {
		if agent.Prompt.Set && strings.TrimSpace(agent.Prompt.Value) != "" {
			settingsFile, err = settings.ValidProjectSettings(projectSettings)
			if err != nil {
				return spawnResult{}, err
			}
			break
		}
	}
	// Provenance depth and pack size refuse first: before a model is admitted, a backend is resolved
	// or any space is allocated.
	space := params.Space
	if !space.Set {
		space = orchd.OfPointer(caller.Space)
	}
	if _, err := admit(ctx, db, state.Presence, settingsFile, space, int64(len(params.Agents)), orchd.OfPointer(caller.Id)); err != nil {
		return spawnResult{}, err
	}
	environment, err := callerEnvironment(caller)
	if err != nil {
		return spawnResult{}, err
	}
	notes := &spawn.SpawnNotes{}
	requested, err := spawn.PlexerRequest(state.Backends, params, settingsFile)
	if err != nil {
		return spawnResult{}, err
	}
	chosen := requested.Backend
	if !params.Host.Set {
		chosen, err = spawn.SpawnBackend(state.Backends, services.Logger, spawn.SpawnBackendSettings{Backend: string(requested.Backend.ID()), Space: params.Space.Value, BackendChosen: requested.BackendChosen}, orchd.OfPointer(environment.Plexer), notes)
		if err != nil {
			return spawnResult{}, err
		}
	}
	admitted, err := admission.AdmitSpawnModels(params, settingsFile, services.Models, state.PackageRoot(), state.Presence)
	if err != nil {
		return spawnResult{}, err
	}
	settings0, err := spawn.PlanSpawn(state.Backends, admitted, settingsFile, placement.MaySpawnBelow(caller.Depth, settingsFile.Fleet.MaxDepth), chosen, state.PackageRoot(), state.Presence)
	if err != nil {
		return spawnResult{}, err
	}
	if err := admission.AdmitSpawn(settings0); err != nil {
		return spawnResult{}, err
	}
	partitionOrder := []string{}
	partitions := map[string][]spawn.SpawnAgentPlan{}
	for _, agent := range settings0.Agents {
		id := string(agent.Backend.ID())
		if _, seen := partitions[id]; !seen {
			partitionOrder = append(partitionOrder, id)
		}
		partitions[id] = append(partitions[id], agent)
	}
	results := []SpawnedFleet{}
	for _, id := range partitionOrder {
		partition := settings0
		partition.Backend = id
		partition.Agents = partitions[id]
		result, err := spawnPartition(ctx, state, deps, params, caller, partition, environment, notes)
		if err != nil {
			return spawnResult{}, err
		}
		kind, err := result.Kind()
		if err != nil {
			return spawnResult{}, err
		}
		if kind != orchd.SpawnResultKindSpawned {
			return result, nil
		}
		spawned, err := result.AsSpawned()
		if err != nil {
			return spawnResult{}, err
		}
		results = append(results, spawned)
	}
	joined, err := JoinSpawned(results, *notes)
	if err != nil {
		return spawnResult{}, err
	}
	var result spawnResult
	if err := result.FromSpawned(joined); err != nil {
		return spawnResult{}, err
	}
	return result, nil
}

// JoinSpawned joins several launches for one request into one result: the first one's place, and
// every launch's agents, panes and harnesses. notes are the lines the whole request reports.
func JoinSpawned(results []SpawnedFleet, notes []string) (SpawnedFleet, error) {
	if len(results) == 0 {
		return SpawnedFleet{}, refusal.NewSpawnRefusalError("spawn requires at least one agent")
	}
	joined := results[0]
	joined.Requested = 0
	joined.Agents = []spawnedAgent{}
	joined.Panes = []spawnPane{}
	joined.Harnesses = []orchd.HarnessTraits{}
	joined.Headless = true
	for _, result := range results {
		joined.Requested += result.Requested
		joined.Agents = append(joined.Agents, result.Agents...)
		joined.Panes = append(joined.Panes, result.Panes...)
		joined.Harnesses = append(joined.Harnesses, result.Harnesses...)
		joined.Headless = joined.Headless && result.Headless
	}
	joined.Notes = append([]string{}, notes...)
	return joined, nil
}

func spawnPartition(ctx context.Context, state *server.DaemonState, deps Deps, params wire.SpawnParams, caller admission.CallerSelf, settings spawn.SpawnSettings, environment agentEnvironment, notes *spawn.SpawnNotes) (spawnResult, error) {
	db := state.Store.Get()
	if len(settings.Agents) == 0 || settings.Agents[0].Backend == nil {
		return spawnResult{}, refusal.NewSpawnRefusalError("spawn requires at least one agent")
	}
	backend := settings.Agents[0].Backend
	// An environment that creates no group can place nothing: spawn headless.
	groupHome := backend.GroupHome()
	if groupHome == nil {
		return executeHeadlessSpawn(ctx, state, deps, params, caller, settings, environment, notes)
	}
	groupLayout := backend.GroupLayout()
	if groupLayout == nil {
		return noEnvironmentRole("this environment does not provide group layout")
	}
	placement, err := placeSpawn(ctx, state, settings, backend, caller, environment, deps)
	if err != nil {
		return spawnResult{}, err
	}
	space := placement.Space
	fleet, err := admission.LiveFleetOf(ctx, db, state.Presence)
	if err != nil {
		return spawnResult{}, err
	}
	names, err := claimNames(fleet, settings.Agents, space)
	if err != nil {
		return spawnResult{}, err
	}
	// `--tab <existing>` fills that tab, balancing as it fills. A home not yet open holds no tab to
	// fill. With no --tab the fleet opens a tab under a rolled label.
	var existing *orchd.BackendGroup
	if settings.Tab.Set && placement.HomeToOpen == nil {
		existing, err = spawn.FindGroupInSpace(ctx, backend, placement.Workspace, settings.Tab.Value)
		if err != nil {
			return spawnResult{}, err
		}
	}
	if existing != nil {
		return growExistingTab(ctx, state, deps, caller, settings, backend, *groupLayout, placement, *existing, names, notes)
	}
	var label string
	if settings.Tab.Set {
		label = settings.Tab.Value
	} else {
		labels, err := spawn.LiveTabLabelsOf(ctx, backend, fleet)
		if err != nil {
			return spawnResult{}, err
		}
		label, err = project.FreeTabLabel(labels, rand.Float64)
		if err != nil {
			return spawnResult{}, err
		}
	}
	return spawnIntoNewTab(ctx, state, deps, fleetSeat{backend: backend, groupHome: *groupHome, placement: placement, self: caller}, settings, label, names, notes)
}

// growExistingTab fills an open tab with the fleet, balancing as it fills.
func growExistingTab(ctx context.Context, state *server.DaemonState, deps Deps, caller admission.CallerSelf, settings spawn.SpawnSettings, backend types.Backend[types.BackendHandle], groupLayout types.GroupLayoutRole[types.BackendHandle], placement types.SpawnPlacement, existing orchd.BackendGroup, names []string, notes *spawn.SpawnNotes) (spawnResult, error) {
	projectDir, err := project.ProjectDirectory(ctx, state.Store.Get(), orchd.OfPointer(caller.Id), settings.Cwd)
	if err != nil {
		return spawnResult{}, err
	}
	launches := map[string]types.LaunchPolicy{}
	for _, name := range names {
		plan, err := planFor(settings, name)
		if err != nil {
			return spawnResult{}, err
		}
		adapter, err := admission.ResolveAdapterOrDie(string(plan.Adapter), state.PackageRoot(), state.Presence)
		if err != nil {
			return spawnResult{}, err
		}
		launched, err := launch.PrepareLaunch(ctx, state, launchRequest(adapter, projectDir, plan.Model, name, plan.ReadOnly, settings.Worker), refusal.NewSpawnRefusalError)
		if err != nil {
			return spawnResult{}, err
		}
		launches[name] = launched
	}
	layout, err := backends.ReadGroupLayout(ctx, groupLayout, existing.Id)
	if err != nil {
		return spawnResult{}, err
	}
	tabName := existing.Label.Else(existing.Id).Value
	if err := admission.AssertTabCapacity(fleetSettings(settings), tabName, int64(len(layout.Placements)), int64(len(names))); err != nil {
		return spawnResult{}, err
	}
	created := spawn.GrowFleetIntoGroup(ctx, deps.Process, state.PackageRoot(), state.Store.Get(), state.Presence, daemonContext(state), settings, spawn.PlacementOf{Space: placement.Space, Workspace: placement.Workspace, Group: existing.Id}, launches, backend, names, caller, groupLayout, notes, server.TerminalPreparer(state))
	return spawnedResult(ctx, state, settings, created, resultFields{headless: false, tab: orchd.Some(tabName), panes: map[string]string{}, notes: *notes})
}

// tabLayout returns the tab's tiling as it reads now: each place, the name the plexer shows for it,
// and its size.
func tabLayout(ctx context.Context, backend types.Backend[types.BackendHandle], role types.GroupLayoutRole[types.BackendHandle], group string) ([]tileLayoutPlace, error) {
	targets, err := spawn.InventoryTargets(ctx, backend)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, target := range targets {
		name := "-"
		if target.Name.Set {
			name = target.Name.Value
		}
		names[fmt.Sprint(target.Handle)] = name
	}
	layout, err := backends.ReadGroupLayout(ctx, role, group)
	if err != nil {
		return nil, err
	}
	places := make([]tileLayoutPlace, 0, len(layout.Placements))
	for _, place := range layout.Placements {
		handle := fmt.Sprint(place.Handle)
		name, ok := names[handle]
		if !ok {
			name = "-"
		}
		places = append(places, tileLayoutPlace{
			Handle: handle,
			Name:   name,
			Size:   fmt.Sprintf("%gx%g @%g,%g", place.Rect.Width, place.Rect.Height, place.Rect.X, place.Rect.Y),
		})
	}
	return places, nil
}

// TileAgent is `tile`: add one agent to an open tab, at the spot the planner picks against the
// tab's live geometry. Growing a fleet is tiling one agent at a time, so `spawn` places by the same planner.
func TileAgent(ctx context.Context, state *server.DaemonState, deps Deps, params wire.TileParams) (wire.TileResult, error) {
	db := state.Store.Get()
	services := state.Services
	caller, err := spawner(ctx, state, params.Caller)
	if err != nil {
		return wire.TileResult{}, err
	}
	directory, projectSettings, err := callerProject(ctx, state, orchd.OfPointer(caller.Id), params.Cwd)
	if err != nil {
		return wire.TileResult{}, err
	}
	settingsFile := projectSettings.Settings
	backend, err := spawn.SelectBackend(state.Backends, params.Plexer.Value, settingsFile)
	if err != nil {
		return wire.TileResult{}, err
	}
	if backend.PlacementInventory() == nil {
		return wire.TileResult{}, refusal.NewSpawnRefusalError(fmt.Sprintf("orch tile requires an environment that places agents; %s places none.", backend.ID()))
	}
	groupHome, groupLayout := backend.GroupHome(), backend.GroupLayout()
	if groupHome == nil || groupLayout == nil {
		reason := "no-environment-role"
		text := "this environment does not provide groups"
		var result wire.TileResult
		if err := result.FromEnvironmentAnswer(orchd.TileResultAnswer{Outcome: "answer", Reason: orchd.EnvironmentAnswerReason(reason), Text: text}); err != nil {
			return wire.TileResult{}, err
		}
		return result, nil
	}
	agent := params.Agent
	adapter, err := admission.ResolveAdapterOrDie(string(agent.Harness), state.PackageRoot(), state.Presence)
	if err != nil {
		return wire.TileResult{}, err
	}
	model, err := admission.AdmitLaunchModel(settingsFile, types.AdapterId(agent.Harness), services.Models, agent.Model, state.PackageRoot(), state.Presence)
	if err != nil {
		return wire.TileResult{}, err
	}
	fleet, err := admission.LiveFleetOf(ctx, db, state.Presence)
	if err != nil {
		return wire.TileResult{}, err
	}
	tab, err := tabs.ResolveTabFor(ctx, state, backend, *groupHome, params.Caller, params.Tab)
	if err != nil {
		return wire.TileResult{}, err
	}
	layout, err := backends.ReadGroupLayout(ctx, *groupLayout, tab.Id)
	if err != nil {
		return wire.TileResult{}, err
	}
	// `tab.workspace` is the plexer's coordinate; orch's space is the caller's own, and the two are
	// never interchanged.
	space := orchd.OfPointer(caller.Space)
	if err := admission.AssertSpawnCapacity(settingsFile, space, 1, fleet.Views, fleet.Presence); err != nil {
		return wire.TileResult{}, err
	}
	tabName := tab.Label.Else(tab.Id).Value
	if err := admission.AssertTabCapacity(settingsFile, tabName, int64(len(layout.Placements)), 1); err != nil {
		return wire.TileResult{}, err
	}
	intent := spawn.WorktreeIntentOf(params.Worktree, settingsFile)
	worker := !placement.MaySpawnBelow(caller.Depth, settingsFile.Fleet.MaxDepth)
	launched, err := launch.PrepareLaunch(ctx, state, launchRequest(adapter, directory, model, agent.Name, nil, worker), refusal.NewSpawnRefusalError)
	if err != nil {
		return wire.TileResult{}, err
	}
	workspace, err := spawn.PrepareWorkspace(deps.Process, params.Cwd, intent, agent.Name, adapter)
	if err != nil {
		return wire.TileResult{}, err
	}
	registeredHeld, err := state.Backends.Backend(types.BackendIdHeld)
	if err != nil {
		return wire.TileResult{}, err
	}
	heldBackend, ok := registeredHeld.Unwrap().(types.Backend[types.BackendHandle])
	if !ok {
		return wire.TileResult{}, fmt.Errorf("held backend does not implement the selected backend handle")
	}
	selected, err := spawn.SelectSpawnForm(orchd.Optional[orchd.FormId]{}, settingsFile.Defaults.Forms, adapter, backend, heldBackend)
	if err != nil {
		return wire.TileResult{}, err
	}
	// Same planner `spawn` uses, off the same tab-wide geometry.
	placement, err := backends.NextTilePlacement(ctx, *groupLayout, tab.Id, settingsFile.Tiling.FirstSplit)
	if err != nil {
		return wire.TileResult{}, err
	}
	thinking := types.ThinkingLevel(agent.Thinking)
	spec := types.TabSpawnSpec{
		PrepareTerminal: server.TerminalPreparer(state),
		Backend:         backend, Adapter: adapter, AdapterId: types.AdapterId(agent.Harness), Name: agent.Name, Cwd: workspace.Cwd, Worktree: workspace.Worktree, Space: space,
		Project:   directory,
		Form:      selected.Form,
		Workspace: orchd.OfPointer(tab.Workspace),
		Group:     tab.Id,
		Placement: &placement,
		Model:     model,
		Thinking:  orchd.Some(thinking),
		Launch:    launched,
		Spawner:   orchd.OfPointer(caller.Id),
		Owner:     orchd.OfPointer(caller.Id),
	}
	created, err := spawn.SpawnOneIntoTab(ctx, db, state.Presence, daemonContext(state), spec)
	if err != nil {
		spawn.DiscardUnusedWorkspace(deps.Process, services.Logger, intent, workspace.Worktree)
		return wire.TileResult{}, refusal.NewSpawnRefusalError("tile failed: " + err.Error())
	}
	extension, err := db.AgentExtension(ctx, created.Key, adapter)
	if err != nil {
		return wire.TileResult{}, err
	}
	places, err := tabLayout(ctx, backend, *groupLayout, tab.Id)
	if err != nil {
		return wire.TileResult{}, err
	}
	form := spec.Form
	result := orchd.TileResultTiled{
		Outcome: "tiled", Tab: layout.Group,
		Agent: spawnedAgent{
			Key: created.Key, Handle: created.Handle, Name: created.Name, Cwd: created.Cwd, Branch: orchd.OfPointer(created.Branch),
			Harness: orchd.AdapterId(agent.Harness), Model: model, Thinking: orchd.ThinkingLevel(agent.Thinking),
		},
		Harness: harnessTraits(adapter, orchd.Some(form), extension),
		Layout:  places,
	}
	tiled, err := orchd.NewTileResultTiled(result)
	if err != nil {
		return wire.TileResult{}, err
	}
	return tiled, nil
}
