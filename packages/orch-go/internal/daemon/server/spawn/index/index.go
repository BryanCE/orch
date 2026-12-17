// Package index is `spawn` and `tile`, done by orchd. The caller's plexer runs on this machine, so
// orchd admits the launch, places it in that plexer (or launches headless, or on a linked host),
// makes each agent's worktree, and launches every agent. The CLI waits for them to come up and reports.
package index

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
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
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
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

// guardOf returns this orchd's grant system for the global file's grant settings.
func guardOf(state *server.DaemonState) func(ctx context.Context, grants types.GrantSettings) (types.Guard, error) {
	return func(ctx context.Context, grants types.GrantSettings) (types.Guard, error) {
		return server.GuardOf(ctx, state, grants)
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
	return self.CallerSelf(ctx, state.Here, state.Store.Get(), state.Presence, self.CallerSelfParams{Caller: *caller})
}

// callerEnvironment returns the caller's recorded place: every spawn starts from where the caller is.
func callerEnvironment(caller admission.CallerSelf) (agentEnvironment, error) {
	if caller.View == nil {
		id := ""
		if caller.Id.Set {
			id = caller.Id.Value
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
	var startup orchd.Optional[orchd.StartupSignal]
	if linked {
		value := orchd.StartupSignal("bridge")
		startup = orchd.Some(value)
	} else if extension.Hooks != nil {
		for _, report := range extension.Hooks.Reports {
			if report == types.HookReportStart {
				value := orchd.StartupSignal("start")
				startup = orchd.Some(value)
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
		Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Cwd: agent.Cwd, Branch: agent.Branch,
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

// harnessLaunch is the form and the extension key one harness launches with in a spawn.
type harnessLaunch struct {
	form orchd.Optional[orchd.FormId]
	key  string
}

// launchesOf groups a spawn's agents by harness, in the order the harnesses first appear. One form and
// one extension per harness in a spawn: `--form` names one form for every agent, else each harness's
// default, and one settings file names the extension.
func launchesOf(settings spawn.SpawnSettings, created []orchd.SpawnCreatedAgent) ([]types.AdapterId, map[types.AdapterId]harnessLaunch, error) {
	order := []types.AdapterId{}
	launches := make(map[types.AdapterId]harnessLaunch)
	for _, agent := range created {
		plan, err := planFor(settings, agent.Name)
		if err != nil {
			return nil, nil, err
		}
		form := plan.Form
		if !form.Set {
			form = plan.RequestedForm
		}
		if _, seen := launches[plan.Adapter]; !seen {
			order = append(order, plan.Adapter)
		}
		launches[plan.Adapter] = harnessLaunch{form: form, key: agent.Key}
	}
	return order, launches, nil
}

// harnessTraitsOf reads the traits of each harness a spawn launched, in order.
func harnessTraitsOf(ctx context.Context, state *server.DaemonState, order []types.AdapterId, launches map[types.AdapterId]harnessLaunch) ([]orchd.HarnessTraits, error) {
	harnesses := make([]orchd.HarnessTraits, 0, len(order))
	for _, id := range order {
		launched := launches[id]
		adapter, err := admission.ResolveAdapterOrDie(id, state.PackageRoot(), state.Presence)
		if err != nil {
			return nil, err
		}
		extension, err := state.Store.Get().AgentExtension(ctx, types.AgentId(launched.key), adapter)
		if err != nil {
			return nil, err
		}
		harnesses = append(harnesses, harnessTraits(adapter, launched.form, extension))
	}
	return harnesses, nil
}

// spawnedAgentsOf describes each agent a spawn started, in order.
func spawnedAgentsOf(settings spawn.SpawnSettings, created []orchd.SpawnCreatedAgent) ([]spawnedAgent, error) {
	agents := make([]spawnedAgent, 0, len(created))
	for _, agent := range created {
		entry, err := spawned(settings, agent)
		if err != nil {
			return nil, err
		}
		agents = append(agents, entry)
	}
	return agents, nil
}

// spawnPanesOf lists the pane each created agent was shown in, for the agents that have one.
func spawnPanesOf(created []orchd.SpawnCreatedAgent, handles map[string]string) []spawnPane {
	panes := make([]spawnPane, 0, len(handles))
	for _, agent := range created {
		if handle, ok := handles[agent.Key]; ok {
			panes = append(panes, spawnPane{Key: agent.Key, Handle: handle})
		}
	}
	return panes
}

// spawnedResult is the spawn's answer: the agents that started and what the CLI needs to watch them come up.
func spawnedResult(ctx context.Context, state *server.DaemonState, settings spawn.SpawnSettings, created []orchd.SpawnCreatedAgent, fields resultFields) (spawnResult, error) {
	order, launches, err := launchesOf(settings, created)
	if err != nil {
		return spawnResult{}, err
	}
	harnesses, err := harnessTraitsOf(ctx, state, order, launches)
	if err != nil {
		return spawnResult{}, err
	}
	agents, err := spawnedAgentsOf(settings, created)
	if err != nil {
		return spawnResult{}, err
	}
	panes := spawnPanesOf(created, fields.panes)
	var host orchd.Optional[string]
	if settings.Host != nil {
		name := settings.Host.Name
		host = orchd.Some(name)
	}
	spawned := SpawnedFleet{
		Outcome: "spawned", Backend: settings.Backend, Headless: fields.headless,
		Host: host, Tab: fields.tab, Requested: int64(len(settings.Agents)),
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
	return plan.Prompt, &orchd.WorkerRequest{Harness: orchd.Some(harness), Context: context}
}

// assertHeadlessCapacity rules on capacity. A host's total is its own: agents bound for a linked
// host are counted and ruled on there.
func assertHeadlessCapacity(thisHost hosts.Here, settingsFile types.OrchSettings, settings spawn.SpawnSettings, space orchd.Optional[string], fleet admission.LiveFleet) error {
	count := int64(len(settings.Agents))
	if settings.Host == nil {
		return admission.AssertSpawnCapacity(thisHost, settingsFile, space, count, fleet.Views, fleet.Presence)
	}
	return admission.AssertSpaceCapacity(settingsFile, space, count, fleet.Views, fleet.Presence)
}

// fleetSettings is the part of a spawn's settings the admission checks read.
func fleetSettings(settings spawn.SpawnSettings) types.OrchSettings {
	return types.OrchSettings{Fleet: settings.Fleet}
}

// admit loads the live fleet and applies the spawn policy.
func admit(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, settingsFile types.OrchSettings, space orchd.Optional[string], count int64, callerID orchd.Optional[string]) (admission.LiveFleet, error) {
	fleet, err := admission.LiveFleetOf(ctx, db, book)
	if err != nil {
		return admission.LiveFleet{}, err
	}
	if err := admission.AssertSpawnPolicy(thisHost, settingsFile, space, count, fleet.Views, fleet.Presence, callerID); err != nil {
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
func executeHeadlessSpawn(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.SpawnParams, caller admission.CallerSelf, settings spawn.SpawnSettings, environment agentEnvironment, notes *spawn.SpawnNotes) (spawnResult, error) {
	db := state.Store.Get()
	services := state.Services
	directory, project0, err := callerProject(ctx, state, caller.Id, settings.Cwd)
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
	fleet, err := admit(ctx, state.Here, db, state.Presence, settingsFile, space, int64(len(settings.Agents)), caller.Id)
	if err != nil {
		return spawnResult{}, err
	}
	if err := assertHeadlessCapacity(state.Here, settingsFile, settings, space, fleet); err != nil {
		return spawnResult{}, err
	}
	maySpawn := placement.MaySpawnBelow(caller.Depth, settingsFile.Fleet.MaxDepth)
	viewers, err := spawn.PlanViewers(ctx, state.Here, spawn.ViewerPlanRequest{Services: services, Backends: state.Backends, Store: db, Settings: settings, Environment: environment, Actor: caller.Id, Guard: guardOf(state)})
	if err != nil {
		return entities.ErrorValue[spawnResult](err)
	}
	names, err := claimNames(fleet, settings.Agents, space)
	if err != nil {
		return spawnResult{}, err
	}
	created, err := launchHeadlessNames(ctx, state, process, params, caller, settings, names, directory, maySpawn, notes)
	if err != nil {
		return spawnResult{}, err
	}
	panes := map[string]string{}
	if viewers != nil {
		host, err := spawn.ViewerHost(state.Here, settings)
		if err != nil {
			return spawnResult{}, err
		}
		shown, err := viewerAgentsOf(settings, created)
		if err != nil {
			return spawnResult{}, err
		}
		panes = spawn.OpenViewers(ctx, *viewers, spawn.ViewerContext{OrchDir: state.Directory, Logger: services.Logger, Cwd: environment.Cwd, Notes: notes}, host, shown)
	}
	return spawnedResult(ctx, state, settings, created, resultFields{headless: true, panes: panes, notes: *notes})
}

// prepareHeadlessAgent plans one named headless agent and, when it has a form, prepares its workspace.
// On another host, --dir names a directory there: nothing here is made or trusted for it.
func prepareHeadlessAgent(ctx context.Context, state *server.DaemonState, process spawn.Process, settings spawn.SpawnSettings, name string) (spawn.SpawnAgentPlan, string, *types.AgentWorktree, error) {
	plan, err := planFor(settings, name)
	if err != nil {
		return spawn.SpawnAgentPlan{}, "", nil, err
	}
	cwd, worktree := settings.Cwd, (*types.AgentWorktree)(nil)
	if plan.Form.Set {
		adapter, err := admission.ResolveAdapterOrDie(plan.Adapter, state.PackageRoot(), state.Presence)
		if err != nil {
			return spawn.SpawnAgentPlan{}, "", nil, err
		}
		workspace, err := spawn.PrepareWorkspace(ctx, process, settings.Cwd, settings.Worktree, name, adapter)
		if err != nil {
			return spawn.SpawnAgentPlan{}, "", nil, err
		}
		cwd, worktree = workspace.Cwd, workspace.Worktree
	}
	return plan, cwd, worktree, nil
}

// launchHeadlessNames launches one headless agent per name, in order. It stops at the first launch that
// fails and returns the agents already launched: a caller told only "failed" retries the whole spawn and
// ends up with a duplicate fleet.
func launchHeadlessNames(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.SpawnParams, caller admission.CallerSelf, settings spawn.SpawnSettings, names []string, directory string, maySpawn bool, notes *spawn.SpawnNotes) ([]orchd.SpawnCreatedAgent, error) {
	services := state.Services
	created := []orchd.SpawnCreatedAgent{}
	for _, name := range names {
		plan, cwd, worktree, err := prepareHeadlessAgent(ctx, state, process, settings, name)
		if err != nil {
			return nil, err
		}
		launched, err := launchHeadless(ctx, state, params, caller, settings, plan, name, cwd, directory, worktree, maySpawn)
		if err != nil {
			message := err.Error()
			spawn.DiscardUnusedWorkspace(ctx, process, services.Logger, settings.Worktree, worktree)
			services.Logger.Error("spawn.failed", orchlog.Text("backend", settings.Backend), orchlog.Text("name", name), orchlog.Text("error", message))
			notes.Push(settings.Backend + " spawn failed for " + name + ": " + message)
			break
		}
		created = append(created, launched)
	}
	return created, nil
}

// viewerAgentsOf returns the launched agents whose spawn needs a viewer pane.
func viewerAgentsOf(settings spawn.SpawnSettings, created []orchd.SpawnCreatedAgent) ([]orchd.SpawnCreatedAgent, error) {
	shown := []orchd.SpawnCreatedAgent{}
	for _, agent := range created {
		plan, err := planFor(settings, agent.Name)
		if err != nil {
			return nil, err
		}
		if spawn.NeedsViewer(plan) {
			shown = append(shown, agent)
		}
	}
	return shown, nil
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
	var wireForm orchd.Optional[orchd.FormId]
	if form.Set {
		value := orchd.FormId(form.Value)
		wireForm = orchd.Some(value)
	}
	var wireWorktree *orchd.AgentWorktree
	var branch orchd.Optional[string]
	if worktree != nil {
		value := orchd.AgentWorktree{
			Path: worktree.Path, Branch: worktree.Branch, Base: worktree.Base,
			Provider: worktree.Provider,
		}
		wireWorktree = &value
		branch = orchd.Some(worktree.Branch)
	}
	repliable := caller.Id.Set
	workerContext := orchd.WorkerCallerContext{MaySpawn: maySpawn, Cwd: cwd, SpawnerRepliable: orchd.Some(repliable)}
	if branch.Set {
		workerContext.WorktreeBranch = branch.Value
	}
	prompt, worker := firstWork(plan, workerContext)
	role := orchd.AgentRole("lead")
	if settings.Worker {
		role = orchd.AgentRole("worker")
	}
	var lane orchd.Optional[string]
	if settings.Lane.Set {
		value := string(settings.Lane.Value)
		lane = orchd.Some(value)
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
		Prompt:   prompt,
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
func prepareAgents(ctx context.Context, state *server.DaemonState, process spawn.Process, settings spawn.SpawnSettings, names []string, projectDir string) ([]types.PreparedAgent, error) {
	prepared := []types.PreparedAgent{}
	fail := func(err error) ([]types.PreparedAgent, error) {
		// No tab exists yet, so a fleet that cannot get all its worktrees leaves none behind.
		for _, item := range prepared {
			spawn.DiscardUnusedWorkspace(ctx, process, state.Services.Logger, settings.Worktree, item.Worktree)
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
		launched, adapter, err := preparePlanLaunch(ctx, state, settings, projectDir, name, plan.Adapter, plan.Model, plan.ReadOnly)
		if err != nil {
			return fail(err)
		}
		workspace, err := spawn.PrepareWorkspace(ctx, process, settings.Cwd, settings.Worktree, name, adapter)
		if err != nil {
			return fail(err)
		}
		key, err := shared.MintAgentId()
		if err != nil {
			spawn.DiscardUnusedWorkspace(ctx, process, state.Services.Logger, settings.Worktree, workspace.Worktree)
			return fail(err)
		}
		form := plan.Form
		env := spawn.SpawnEnv(state.Directory, key, adapter, &form, launched)
		prepared = append(prepared, types.PreparedAgent{Name: name, Cwd: workspace.Cwd, Key: key, Launch: launched, Env: env, Worktree: workspace.Worktree})
	}
	return prepared, nil
}

// preparePlanLaunch resolves an agent's adapter and prepares its launch policy.
func preparePlanLaunch(ctx context.Context, state *server.DaemonState, settings spawn.SpawnSettings, projectDir, name string, adapterID types.AdapterId, model string, readOnly *types.ReadOnly) (types.LaunchPolicy, types.AgentAdapter, error) {
	adapter, err := admission.ResolveAdapterOrDie(adapterID, state.PackageRoot(), state.Presence)
	if err != nil {
		return types.LaunchPolicy{}, types.AgentAdapter{}, err
	}
	launched, err := launch.PrepareLaunch(ctx, state, launchRequest(adapter, projectDir, model, name, readOnly, settings.Worker), refusal.NewSpawnRefusalError)
	return launched, adapter, err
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
	groupID    types.GroupId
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
	role := backend.Roles().GroupLayout
	if role == nil {
		return nil, true, nil
	}
	tile, err := backends.NextTilePlacement(ctx, *role, place.groupID, place.firstSplit)
	if err != nil {
		return nil, false, err
	}
	placement := backend.Roles().Placement
	if placement == nil {
		return nil, false, errors.New("environment cannot place an agent")
	}
	group := place.groupID
	opened, err := (*placement).Open(ctx, types.PlacementRequest[types.BackendHandle]{Cwd: item.Cwd, Workspace: place.workspace, Group: orchd.Some(string(group)), Split: orchd.Some(tile.Split), TargetHandle: tile.TargetHandle, Env: item.Env})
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
	groupID   types.GroupId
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
				state.Services.Logger.ForAgent(types.AgentId(item.Key)).Error("spawn.launch-failed", fields...)
			}, item.Name, err, "launch agent", "launch", notes, &failures)
			continue
		}
		created = append(created, agent)
	}
	return created, failures, nil
}

// launchOne launches one prepared agent into the place that opened for it.
func launchOne(ctx context.Context, state *server.DaemonState, item types.PreparedAgent, plan spawn.LocalSpawnAgentPlan, where launchContext) (orchd.SpawnCreatedAgent, error) {
	adapter, err := admission.ResolveAdapterOrDie(plan.Adapter, state.PackageRoot(), state.Presence)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	projectDir, err := project.ProjectDirectory(ctx, state.Store.Get(), where.self.Id, where.settings.Cwd)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	thinking := plan.Thinking
	group := where.groupID
	key := item.Key
	return spawn.SpawnOneIntoTab(ctx, state.Here, state.Store.Get(), state.Presence, &state.Waits.Agent, daemonContext(state), types.TabSpawnSpec{
		PrepareTerminal: server.TerminalPreparer(state),
		Backend:         where.backend, Adapter: adapter, AdapterId: plan.Adapter, Name: item.Name, Cwd: item.Cwd, Space: where.space, Workspace: where.workspace, Group: string(group),
		Project: projectDir,
		Form:    plan.Form, Model: plan.Model, Thinking: orchd.Some(thinking), Launch: item.Launch,
		Worktree: item.Worktree, Lane: where.settings.Lane,
		Spawner: where.self.Id, Owner: where.self.Id,
		IntoHandle: item.Handle, Key: orchd.Some(key), Env: item.Env,
	})
}

// placeSpawn decides where this spawn lands, and whether it fits there. orch's own grouping and the
// plexer's coordinate are never interchanged: capacity, names and the agent record are orch's; the
// group and placement requests take the coordinate.
func placeSpawn(ctx context.Context, state *server.DaemonState, settings spawn.SpawnSettings, backend types.Backend[types.BackendHandle], caller admission.CallerSelf, environment agentEnvironment) (types.SpawnPlacement, error) {
	db := state.Store.Get()
	_, projectSettings, err := callerProject(ctx, state, caller.Id, settings.Cwd)
	if err != nil {
		return types.SpawnPlacement{}, err
	}
	settingsFile := projectSettings.Settings
	space := settings.Space
	if !space.Set {
		space = caller.Space
	}
	var packRoot orchd.Optional[string]
	if caller.View != nil {
		packRoot = orchd.Some(caller.View.RootAgentId)
	}
	placement, err := spawn.ResolveSpawnPlacement(ctx, db, types.SpawnPlacementRequest{
		Services: daemonContext(state), Backend: backend, Space: space,
		PackRootId:   packRoot,
		CallerPlexer: environment.Plexer,
		CallerHandle: environment.Handle,
		GrantNewHome: func() (types.GrantAction, error) {
			installed, err := state.Services.GlobalSettings()
			if err != nil {
				return types.GrantAction{}, err
			}
			guard, err := server.GuardOf(ctx, state, installed.Grants)
			if err != nil {
				return types.GrantAction{}, err
			}
			return admission.AssertNewSpaceGranted(ctx, caller.Id, settings, backend, guard)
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
	if err := admission.AssertSpawnCapacity(state.Here, settingsFile, placement.Space, int64(len(settings.Agents)), fleet.Views, fleet.Presence); err != nil {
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
		Services: daemonContext(state), Backend: seat.backend, Home: *seat.placement.HomeToOpen, Cwd: prepared[0].Cwd, LabelDirectory: settings.Cwd, Env: prepared[0].Env, Actor: seat.self.Id,
	})
	if err != nil {
		return orchd.BackendGroup{}, orchd.Optional[string]{}, err
	}
	group, err := seatFleetInHome(ctx, seat.backend, seat.groupHome, home, label, prepared)
	coordinate := home.Coordinate
	return group, orchd.Some(coordinate), err
}

// spawnIntoNewTab opens a tab under label, seats the fleet in it, and launches every agent that got a place.
func spawnIntoNewTab(ctx context.Context, state *server.DaemonState, process spawn.Process, seat fleetSeat, settings spawn.SpawnSettings, label string, names []string, notes *spawn.SpawnNotes) (spawnResult, error) {
	if err := admission.AssertTabCapacity(fleetSettings(settings), label, 0, int64(len(names))); err != nil {
		return spawnResult{}, err
	}
	projectDir, err := project.ProjectDirectory(ctx, state.Store.Get(), seat.self.Id, settings.Cwd)
	if err != nil {
		return spawnResult{}, err
	}
	prepared, err := prepareAgents(ctx, state, process, settings, names, projectDir)
	if err != nil {
		return spawnResult{}, err
	}
	group, workspace, err := seatFleet(ctx, state, seat, settings, label, prepared)
	if err != nil {
		return spawnResult{}, err
	}
	placeFailures := placeRemainingAgents(ctx, state, seat.backend, prepared, groupPlace{groupID: types.GroupId(group.Id), workspace: workspace, firstSplit: settings.Tiling.FirstSplit}, notes)
	created, failures, err := launchPrepared(ctx, state, prepared, launchContext{settings: settings, backend: seat.backend, space: seat.placement.Space, workspace: workspace, groupID: types.GroupId(group.Id), self: seat.self}, notes)
	if err != nil {
		return spawnResult{}, err
	}
	launched := map[string]bool{}
	for _, agent := range created {
		launched[agent.Key] = true
	}
	for _, item := range prepared {
		if !launched[item.Key] {
			spawn.DiscardUnusedWorkspace(ctx, process, state.Services.Logger, settings.Worktree, item.Worktree)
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

// settingsWithPrompts returns the project's settings, validated when the request carries a prompt.
func settingsWithPrompts(projectSettings types.ProjectSettings, params wire.SpawnParams) (types.OrchSettings, error) {
	for _, agent := range params.Agents {
		if agent.Prompt.Set && strings.TrimSpace(agent.Prompt.Value) != "" {
			return settings.ValidProjectSettings(projectSettings)
		}
	}
	return projectSettings.Settings, nil
}

// planCallerSpawn resolves the backend the spawn lands on and plans every agent against it.
func planCallerSpawn(ctx context.Context, state *server.DaemonState, params wire.SpawnParams, caller admission.CallerSelf, settingsFile types.OrchSettings, environment agentEnvironment, notes *spawn.SpawnNotes) (spawn.SpawnSettings, error) {
	services := state.Services
	requested, err := spawn.PlexerRequest(ctx, state.Backends, params, settingsFile)
	if err != nil {
		return spawn.SpawnSettings{}, err
	}
	chosen := requested.Backend
	if !params.Host.Set {
		chosen, err = spawn.SpawnBackend(ctx, state.Backends, services.Logger, spawn.SpawnBackendSettings{Backend: string(requested.Backend.ID()), Space: params.Space.Value, BackendChosen: requested.BackendChosen}, environment.Plexer, notes)
		if err != nil {
			return spawn.SpawnSettings{}, err
		}
	}
	admitted, err := admission.AdmitSpawnModels(params, settingsFile, services.Models, state.PackageRoot(), state.Presence)
	if err != nil {
		return spawn.SpawnSettings{}, err
	}
	settings0, err := spawn.PlanSpawn(ctx, state.Backends, admitted, settingsFile, placement.MaySpawnBelow(caller.Depth, settingsFile.Fleet.MaxDepth), chosen, state.PackageRoot(), state.Presence)
	if err != nil {
		return spawn.SpawnSettings{}, err
	}
	if err := admission.AdmitSpawn(state.Here, settings0); err != nil {
		return spawn.SpawnSettings{}, err
	}
	return settings0, nil
}

// spawnAcrossBackends launches each backend's agents as its own partition and joins the launches into one result.
func spawnAcrossBackends(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.SpawnParams, caller admission.CallerSelf, settings0 spawn.SpawnSettings, environment agentEnvironment, notes *spawn.SpawnNotes) (spawnResult, error) {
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
		result, err := spawnPartition(ctx, state, process, params, caller, partition, environment, notes)
		if err != nil {
			return spawnResult{}, err
		}
		spawned, ok, err := placedFleetOf(result)
		if err != nil {
			return spawnResult{}, err
		}
		if !ok {
			return result, nil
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

// placedFleetOf returns the fleet a launch placed, and false when the launch answered with something else.
func placedFleetOf(result spawnResult) (SpawnedFleet, bool, error) {
	variant, err := result.Variant()
	if err != nil {
		return SpawnedFleet{}, false, err
	}
	switch placed := variant.(type) {
	case orchd.Spawned:
		return placed, true, nil
	case orchd.EnvironmentAnswer:
		return SpawnedFleet{}, false, nil
	}
	return SpawnedFleet{}, false, fmt.Errorf("spawn: unhandled spawn result %T", variant)
}

// SpawnAgents is `spawn`: admit, place and launch the caller's agents.
func SpawnAgents(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.SpawnParams) (spawnResult, error) {
	db := state.Store.Get()
	caller, err := spawner(ctx, state, params.Caller)
	if err != nil {
		return spawnResult{}, err
	}
	_, projectSettings, err := callerProject(ctx, state, caller.Id, params.Cwd)
	if err != nil {
		return spawnResult{}, err
	}
	settingsFile, err := settingsWithPrompts(projectSettings, params)
	if err != nil {
		return spawnResult{}, err
	}
	// Provenance depth and pack size refuse first: before a model is admitted, a backend is resolved
	// or any space is allocated.
	space := params.Space
	if !space.Set {
		space = caller.Space
	}
	if _, err := admit(ctx, state.Here, db, state.Presence, settingsFile, space, int64(len(params.Agents)), caller.Id); err != nil {
		return spawnResult{}, err
	}
	environment, err := callerEnvironment(caller)
	if err != nil {
		return spawnResult{}, err
	}
	notes := &spawn.SpawnNotes{}
	settings0, err := planCallerSpawn(ctx, state, params, caller, settingsFile, environment, notes)
	if err != nil {
		return spawnResult{}, err
	}
	return spawnAcrossBackends(ctx, state, process, params, caller, settings0, environment, notes)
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

// partitionBackend returns the backend a partition's agents launch on, refusing a partition with no agent.
func partitionBackend(settings spawn.SpawnSettings) (types.Backend[types.BackendHandle], error) {
	if len(settings.Agents) == 0 || settings.Agents[0].Backend == nil {
		return nil, refusal.NewSpawnRefusalError("spawn requires at least one agent")
	}
	return settings.Agents[0].Backend, nil
}

// findOpenTab returns the open tab `--tab` names. A home not yet open holds no tab to fill.
func findOpenTab(ctx context.Context, backend types.Backend[types.BackendHandle], settings spawn.SpawnSettings, placement types.SpawnPlacement) (*orchd.BackendGroup, error) {
	if !settings.Tab.Set || placement.HomeToOpen != nil {
		return nil, nil
	}
	return spawn.FindGroupInSpace(ctx, backend, placement.Workspace, settings.Tab.Value)
}

// pickTabLabel names the new tab: the label `--tab` gives, else a free rolled label.
func pickTabLabel(ctx context.Context, backend types.Backend[types.BackendHandle], settings spawn.SpawnSettings, fleet admission.LiveFleet) (string, error) {
	if settings.Tab.Set {
		return settings.Tab.Value, nil
	}
	labels, err := spawn.LiveTabLabelsOf(ctx, backend, fleet)
	if err != nil {
		return "", err
	}
	return project.FreeTabLabel(labels, rand.Float64)
}

func spawnPartition(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.SpawnParams, caller admission.CallerSelf, settings spawn.SpawnSettings, environment agentEnvironment, notes *spawn.SpawnNotes) (spawnResult, error) {
	db := state.Store.Get()
	backend, err := partitionBackend(settings)
	if err != nil {
		return spawnResult{}, err
	}
	// An environment that creates no group can place nothing: spawn headless.
	groupHome := backend.Roles().GroupHome
	if groupHome == nil {
		return executeHeadlessSpawn(ctx, state, process, params, caller, settings, environment, notes)
	}
	groupLayout := backend.Roles().GroupLayout
	if groupLayout == nil {
		return noEnvironmentRole("this environment does not provide group layout")
	}
	placement, err := placeSpawn(ctx, state, settings, backend, caller, environment)
	if err != nil {
		return spawnResult{}, err
	}
	space := placement.Space
	fleet, err := admission.LiveFleetOf(ctx, db, state.Presence)
	if err != nil {
		return entities.ErrorValue[spawnResult](err)
	}
	names, err := claimNames(fleet, settings.Agents, space)
	if err != nil {
		return spawnResult{}, err
	}
	// `--tab <existing>` fills that tab, balancing as it fills. With no --tab the fleet opens a tab
	// under a rolled label.
	existing, err := findOpenTab(ctx, backend, settings, placement)
	if err != nil {
		return spawnResult{}, err
	}
	if existing != nil {
		return growExistingTab(ctx, state, process, caller, settings, backend, *groupLayout, placement, *existing, names, notes)
	}
	label, err := pickTabLabel(ctx, backend, settings, fleet)
	if err != nil {
		return spawnResult{}, err
	}
	return spawnIntoNewTab(ctx, state, process, fleetSeat{backend: backend, groupHome: *groupHome, placement: placement, self: caller}, settings, label, names, notes)
}

// growExistingTab fills an open tab with the fleet, balancing as it fills.
func growExistingTab(ctx context.Context, state *server.DaemonState, process spawn.Process, caller admission.CallerSelf, settings spawn.SpawnSettings, backend types.Backend[types.BackendHandle], groupLayout types.GroupLayoutRole[types.BackendHandle], placement types.SpawnPlacement, existing orchd.BackendGroup, names []string, notes *spawn.SpawnNotes) (spawnResult, error) {
	projectDir, err := project.ProjectDirectory(ctx, state.Store.Get(), caller.Id, settings.Cwd)
	if err != nil {
		return spawnResult{}, err
	}
	launches := map[string]types.LaunchPolicy{}
	for _, name := range names {
		plan, err := planFor(settings, name)
		if err != nil {
			return spawnResult{}, err
		}
		launched, _, err := preparePlanLaunch(ctx, state, settings, projectDir, name, plan.Adapter, plan.Model, plan.ReadOnly)
		if err != nil {
			return spawnResult{}, err
		}
		launches[name] = launched
	}
	layout, err := backends.ReadGroupLayout(ctx, groupLayout, types.GroupId(existing.Id))
	if err != nil {
		return spawnResult{}, err
	}
	tabName := existing.Label.Else(existing.Id).Value
	if err := admission.AssertTabCapacity(fleetSettings(settings), tabName, int64(len(layout.Placements)), int64(len(names))); err != nil {
		return spawnResult{}, err
	}
	created := spawn.GrowFleetIntoGroup(ctx, process, state.PackageRoot(), state.Store.Get(), state.Presence, &state.Waits.Agent, daemonContext(state), settings, spawn.PlacementOf{Space: placement.Space, Workspace: placement.Workspace, Group: existing.Id}, launches, backend, names, caller, groupLayout, notes, server.TerminalPreparer(state))
	return spawnedResult(ctx, state, settings, created, resultFields{headless: false, tab: orchd.Some(tabName), panes: map[string]string{}, notes: *notes})
}

// tabLayout returns the tab's tiling as it reads now: each place, the name the plexer shows for it,
// and its size.
func tabLayout(ctx context.Context, backend types.Backend[types.BackendHandle], role types.GroupLayoutRole[types.BackendHandle], group types.GroupId) ([]tileLayoutPlace, error) {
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

// noGroupsTileAnswer is the answer to `tile` in an environment that provides no groups.
func noGroupsTileAnswer() (wire.TileResult, error) {
	reason := "no-environment-role"
	text := "this environment does not provide groups"
	var result wire.TileResult
	if err := result.FromEnvironmentAnswer(orchd.TileResultAnswer{Outcome: "answer", Reason: orchd.EnvironmentAnswerReason(reason), Text: text}); err != nil {
		return wire.TileResult{}, err
	}
	return result, nil
}

// tileTarget is the open tab a `tile` lands in, with the adapter and model its agent launches with.
type tileTarget struct {
	adapter types.AgentAdapter
	model   string
	tab     orchd.BackendGroup
	layout  types.BackendGroupLayout[types.BackendHandle]
}

// resolveTileTarget admits the agent's harness and model, finds the tab `tile` names and checks the
// caller's capacity and the tab's.
func resolveTileTarget(ctx context.Context, state *server.DaemonState, params wire.TileParams, caller admission.CallerSelf, settingsFile types.OrchSettings, backend types.Backend[types.BackendHandle], groupHome types.GroupHomeRole[types.BackendHandle], groupLayout types.GroupLayoutRole[types.BackendHandle]) (tileTarget, error) {
	agent := params.Agent
	adapter, err := admission.ResolveAdapterOrDie(agent.Harness, state.PackageRoot(), state.Presence)
	if err != nil {
		return tileTarget{}, err
	}
	model, err := admission.AdmitLaunchModel(settingsFile, types.AdapterId(agent.Harness), state.Services.Models, agent.Model, state.PackageRoot(), state.Presence)
	if err != nil {
		return tileTarget{}, err
	}
	fleet, err := admission.LiveFleetOf(ctx, state.Store.Get(), state.Presence)
	if err != nil {
		return tileTarget{}, err
	}
	tab, err := tabs.ResolveTabFor(ctx, state, backend, groupHome, params.Caller, params.Tab)
	if err != nil {
		return tileTarget{}, err
	}
	layout, err := backends.ReadGroupLayout(ctx, groupLayout, types.GroupId(tab.Id))
	if err != nil {
		return tileTarget{}, err
	}
	// `tab.workspace` is the plexer's coordinate; orch's space is the caller's own, and the two are
	// never interchanged.
	space := caller.Space
	if err := admission.AssertSpawnCapacity(state.Here, settingsFile, space, 1, fleet.Views, fleet.Presence); err != nil {
		return tileTarget{}, err
	}
	tabName := tab.Label.Else(tab.Id).Value
	if err := admission.AssertTabCapacity(settingsFile, tabName, int64(len(layout.Placements)), 1); err != nil {
		return tileTarget{}, err
	}
	return tileTarget{adapter: adapter, model: model, tab: tab, layout: layout}, nil
}

// spawnTileAgent launches the agent and places it in the target tab, at the spot the planner picks
// against the tab's live geometry. It returns the agent created and the spec it was created from.
func spawnTileAgent(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.TileParams, caller admission.CallerSelf, directory string, settingsFile types.OrchSettings, backend types.Backend[types.BackendHandle], groupLayout types.GroupLayoutRole[types.BackendHandle], target tileTarget) (orchd.SpawnCreatedAgent, types.TabSpawnSpec, error) {
	agent := params.Agent
	intent := spawn.WorktreeIntentOf(params.Worktree, settingsFile)
	worker := !placement.MaySpawnBelow(caller.Depth, settingsFile.Fleet.MaxDepth)
	launched, err := launch.PrepareLaunch(ctx, state, launchRequest(target.adapter, directory, target.model, agent.Name, nil, worker), refusal.NewSpawnRefusalError)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, types.TabSpawnSpec{}, err
	}
	workspace, err := spawn.PrepareWorkspace(ctx, process, params.Cwd, intent, agent.Name, target.adapter)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, types.TabSpawnSpec{}, err
	}
	registeredHeld, err := state.Backends.Backend(types.BackendIdHeld)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, types.TabSpawnSpec{}, err
	}
	selected, err := spawn.SelectSpawnForm(orchd.Optional[orchd.FormId]{}, settingsFile.Defaults.Forms, target.adapter, backend, registeredHeld)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, types.TabSpawnSpec{}, err
	}
	// Same planner `spawn` uses, off the same tab-wide geometry.
	slot, err := backends.NextTilePlacement(ctx, groupLayout, types.GroupId(target.tab.Id), settingsFile.Tiling.FirstSplit)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, types.TabSpawnSpec{}, err
	}
	spec := types.TabSpawnSpec{
		PrepareTerminal: server.TerminalPreparer(state),
		Backend:         backend, Adapter: target.adapter, AdapterId: types.AdapterId(agent.Harness), Name: agent.Name, Cwd: workspace.Cwd, Worktree: workspace.Worktree, Space: caller.Space,
		Project:   directory,
		Form:      selected.Form,
		Workspace: target.tab.Workspace,
		Group:     target.tab.Id,
		Placement: &slot,
		Model:     target.model,
		Thinking:  orchd.Some(types.ThinkingLevel(agent.Thinking)),
		Launch:    launched,
		Spawner:   caller.Id,
		Owner:     caller.Id,
	}
	created, err := spawn.SpawnOneIntoTab(ctx, state.Here, state.Store.Get(), state.Presence, &state.Waits.Agent, daemonContext(state), spec)
	if err != nil {
		spawn.DiscardUnusedWorkspace(ctx, process, state.Services.Logger, intent, workspace.Worktree)
		return orchd.SpawnCreatedAgent{}, types.TabSpawnSpec{}, refusal.NewSpawnRefusalError("tile failed: " + err.Error())
	}
	return created, spec, nil
}

// tiledAnswer is the answer to `tile`: the agent placed, its harness, and the tab's layout as it reads now.
func tiledAnswer(ctx context.Context, state *server.DaemonState, params wire.TileParams, backend types.Backend[types.BackendHandle], groupLayout types.GroupLayoutRole[types.BackendHandle], target tileTarget, created orchd.SpawnCreatedAgent, spec types.TabSpawnSpec) (wire.TileResult, error) {
	agent := params.Agent
	extension, err := state.Store.Get().AgentExtension(ctx, types.AgentId(created.Key), target.adapter)
	if err != nil {
		return wire.TileResult{}, err
	}
	places, err := tabLayout(ctx, backend, groupLayout, types.GroupId(target.tab.Id))
	if err != nil {
		return wire.TileResult{}, err
	}
	result := orchd.TileResultTiled{
		Outcome: "tiled", Tab: target.layout.Group,
		Agent: spawnedAgent{
			Key: created.Key, Handle: created.Handle, Name: created.Name, Cwd: created.Cwd, Branch: created.Branch,
			Harness: orchd.AdapterId(agent.Harness), Model: target.model, Thinking: orchd.ThinkingLevel(agent.Thinking),
		},
		Harness: harnessTraits(target.adapter, orchd.Some(spec.Form), extension),
		Layout:  places,
	}
	tiled, err := orchd.NewTileResultTiled(result)
	if err != nil {
		return wire.TileResult{}, err
	}
	return tiled, nil
}

// TileAgent is `tile`: add one agent to an open tab, at the spot the planner picks against the
// tab's live geometry. Growing a fleet is tiling one agent at a time, so `spawn` places by the same planner.
func TileAgent(ctx context.Context, state *server.DaemonState, process spawn.Process, params wire.TileParams) (wire.TileResult, error) {
	caller, err := spawner(ctx, state, params.Caller)
	if err != nil {
		return wire.TileResult{}, err
	}
	directory, projectSettings, err := callerProject(ctx, state, caller.Id, params.Cwd)
	if err != nil {
		return wire.TileResult{}, err
	}
	settingsFile := projectSettings.Settings
	backend, err := spawn.SelectBackend(ctx, state.Backends, params.Plexer.Value, settingsFile)
	if err != nil {
		return wire.TileResult{}, err
	}
	if backend.Roles().PlacementInventory == nil {
		return wire.TileResult{}, refusal.NewSpawnRefusalError(fmt.Sprintf("orch tile requires an environment that places agents; %s places none.", backend.ID()))
	}
	groupHome, groupLayout := backend.Roles().GroupHome, backend.Roles().GroupLayout
	if groupHome == nil || groupLayout == nil {
		return noGroupsTileAnswer()
	}
	target, err := resolveTileTarget(ctx, state, params, caller, settingsFile, backend, *groupHome, *groupLayout)
	if err != nil {
		return wire.TileResult{}, err
	}
	created, spec, err := spawnTileAgent(ctx, state, process, params, caller, directory, settingsFile, backend, *groupLayout, target)
	if err != nil {
		return wire.TileResult{}, err
	}
	return tiledAnswer(ctx, state, params, backend, *groupLayout, target, created, spec)
}
