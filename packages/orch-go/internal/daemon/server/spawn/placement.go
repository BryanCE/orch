package spawn

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/project"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// SpawnNotes are the lines a spawn reports to whoever asked for it, in the order they happened:
// warnings about an agent that did not come up, and why a launch went headless.
type SpawnNotes []string

// Push adds one line.
func (notes *SpawnNotes) Push(line string) { *notes = append(*notes, line) }

// Process is what starting a process for a worktree reads from the machine: the environment, the
// worktree tool's exec, and the runner.
type Process struct {
	Getenv func(string) string
	Exec   types.WorktreeExec
	Runner run.Runner
}

// homeName is the name a home orch opens for itself carries: the directory the fleet works in. A
// workspace called `orch/orch` says which repo is inside it; the fleet's first slice name, which this
// used to take, said only what the first agent was doing at the time.
func homeName(directory string, subject types.HomeSubject) string {
	_, id := subject.Key()
	if directory == "" || directory == "/" {
		return id
	}
	return filepath.Base(directory)
}

// ResolveSpawnPlacement decides where this fleet goes: orch's own space and the plexer's workspace, apart.
//
// The coordinate a plexer hands back is NOT an orch noun. This used to return it as the space id,
// which both printed a plexer's word as a name a human chose and produced a space `requireSpace` then
// refused.
//
// E8: an orch spawning into a plexer it is not itself inside gets its own new home so its pack is
// visibly separate from other orchs' work and from the human's own agents. Allowable, but never
// unmarked, and never unasked. This decides that a home is owed and asks for it; OpenFleetHome opens it.
//
// A7: a space is user-created and OPTIONAL. Nothing here mints one; with none set the reachability
// boundary is the repo root.
func ResolveSpawnPlacement(ctx context.Context, db *store.Store, request types.SpawnPlacementRequest) (types.SpawnPlacement, error) {
	backend, space, packRootID, callerPlexer, callerHandle, grantNewHome := request.Backend, request.Space, request.PackRootId, request.CallerPlexer, request.CallerHandle, request.GrantNewHome
	// A space the user named is where the agents are FILED, whether or not this plexer holds a home
	// for it. A home recorded in another plexer is not this one's to drive, so its absence here is
	// simply no coordinate.
	if space.Set {
		listed, err := listedHome(ctx, db, types.SpaceHome{Space: types.SpaceId(space.Value)}, backend)
		if err != nil {
			return types.SpawnPlacement{}, err
		}
		return types.SpawnPlacement{Space: space, Workspace: listed}, nil
	}
	// Already inside this plexer: the fleet lands beside the caller, so there is no window to open
	// and nothing to ask the human for. WHERE the caller sits is an environment fact orch RECORDED at
	// spawn or registration (Rule 11). It arrives as a fact; this function probes nothing. The plexer
	// says which of its coordinates holds that place.
	if callerPlexer == orchd.Some(string(backend.ID())) {
		coordinate, err := callerCoordinate(ctx, backend, callerHandle)
		if err != nil {
			return types.SpawnPlacement{}, err
		}
		return types.SpawnPlacement{Workspace: coordinate}, nil
	}
	// Whether this environment can hold a home at all is read from the COMPOSED ROLE, never from
	// whether a method happens to exist (E13). Its absence is the answer, not a failure (E14): the
	// plexer places the fleet on its own default.
	if backend.Roles().SpaceHome == nil || !packRootID.Set {
		return types.SpawnPlacement{}, nil
	}
	subject := types.PackHome{Root: types.AgentId(packRootID.Value)}
	existing, err := listedHome(ctx, db, subject, backend)
	if err != nil {
		return types.SpawnPlacement{}, err
	}
	if existing.Set {
		return types.SpawnPlacement{Workspace: existing}, nil
	}
	grant, err := grantNewHome()
	if err != nil {
		return types.SpawnPlacement{}, err
	}
	return types.SpawnPlacement{HomeToOpen: &types.HomeToOpen{Subject: subject, Grant: grant}}, nil
}

// listedHome is the recorded home coordinate this plexer still lists for a subject. A plexer with no
// home role lists nothing, so the recorded coordinate stands.
func listedHome(ctx context.Context, db *store.Store, subject types.HomeSubject, backend types.Backend[types.BackendHandle]) (orchd.Optional[string], error) {
	var role types.SpaceHomeRole[types.BackendHandle]
	if held := backend.Roles().SpaceHome; held != nil {
		role = *held
	}
	return server.ListedHomeHandle(ctx, db, subject, backend.ID(), role)
}

// callerCoordinate is the plexer coordinate holding the caller's recorded place. A caller with no
// recorded place, or one the plexer no longer lists, resolves no coordinate; the plexer then refuses
// to place rather than pick a workspace of its own.
func callerCoordinate(ctx context.Context, backend types.Backend[types.BackendHandle], callerHandle orchd.Optional[string]) (orchd.Optional[string], error) {
	inventory := backend.Roles().PlacementInventory
	if !callerHandle.Set || inventory == nil {
		return orchd.Optional[string]{}, nil
	}
	return (*inventory).CoordinateOf(ctx, types.PlacedHandle(callerHandle.Value))
}

// OpenFleetHome opens the home ResolveSpawnPlacement said this fleet is owed. The home's root place
// is opened under the first agent's environment, because that agent launches in it: a second group
// beside an empty root is the tab nobody asked for.
func OpenFleetHome(ctx context.Context, state *server.DaemonState, request types.OpenFleetHomeRequest) (types.CreatedHome[types.BackendHandle], error) {
	backend := request.Backend
	role := backend.Roles().SpaceHome
	if role == nil {
		return types.CreatedHome[types.BackendHandle]{}, refusal.NewSpawnRefusalError(string(backend.ID()) + " cannot open a home for this fleet")
	}
	grant := request.Home.Grant
	created, err := server.OpenHome(ctx, state, types.OpenHomeRequest{
		Services: request.Services, Subject: request.Home.Subject, PlexerId: backend.ID(), Home: *role,
		Cwd: request.Cwd, Label: homeName(request.LabelDirectory, request.Home.Subject), Env: request.Env, Grant: &grant, Actor: request.Actor,
	})
	if err != nil {
		return types.CreatedHome[types.BackendHandle]{}, refusal.NewSpawnRefusalError("could not open a home for this fleet: " + err.Error())
	}
	return created, nil
}

// SpawnEnv is the env one agent launches into: its credential, the orch dir, and the env its launch
// policy sets.
//
// The single spawn-into-a-group pipeline is shared by `orch spawn` and `orch tile`. ONE key per
// agent: the identity is minted before launch and passed as the launch credential; the name and the
// backend handle are recorded beside it as plain fields, never folded into it. The caller owns error
// policy (warn-and-continue vs die); this returns the backend failure.
func SpawnEnv(orchDir types.OrchDir, key string, adapter types.AgentAdapter, form *types.FormId, launch types.LaunchPolicy) map[string]string {
	env := map[string]string{orchd.LaunchEnv: key, "ORCH_DIR": string(orchDir)}
	for name, value := range launch.Env {
		env[name] = value
	}
	for name, value := range server.TerminalClientEnv(adapter, form) {
		env[name] = value
	}
	return env
}

func resolveSpawnPlace(ctx context.Context, spec types.TabSpawnSpec, env map[string]string) (*types.BackendHandle, error) {
	if spec.Placement == nil {
		return spec.IntoHandle, nil
	}
	placement := spec.Backend.Roles().Placement
	if placement == nil {
		return nil, errors.New("environment cannot place an agent")
	}
	opened, err := (*placement).Open(ctx, types.PlacementRequest[types.BackendHandle]{
		Cwd: spec.Cwd, Workspace: spec.Workspace, Group: orchd.Some(spec.Group), Split: orchd.Some(spec.Placement.Split), TargetHandle: spec.Placement.TargetHandle, Env: env,
	})
	if err != nil {
		return nil, err
	}
	handle := opened.Handle
	return &handle, nil
}

func spawnOptsOf(orchDir types.OrchDir, spec types.TabSpawnSpec, key string, env map[string]string, thinking types.ThinkingLevel) types.BackendSpawnOpts {
	workers := spec.Launch.Workers
	worker := spec.Launch.Worker
	extension := spec.Launch.Extension
	model := spec.Model
	name := spec.Name
	cwd := spec.Cwd
	group := spec.Group
	return types.BackendSpawnOpts{
		Form: spec.Form, Key: orchd.Some(key), Env: env, Cwd: cwd, Name: orchd.Some(name), Workspace: spec.Workspace, Group: orchd.Some(group),
		OrchDir: orchDir, Project: spec.Project, Model: orchd.Some(model), Thinking: orchd.Some(thinking), AllowedModels: spec.Launch.AllowedModels,
		Tools: spec.Launch.Tools, Workers: &workers, Worker: orchd.Some(worker), Extension: orchd.Some(extension),
	}
}

func launchSpawnBackend(ctx context.Context, spec types.TabSpawnSpec, opts types.BackendSpawnOpts, place *types.BackendHandle) (types.BackendHandle, error) {
	opts.IntoHandle = place
	handle, err := spec.Backend.Spawn(ctx, spec.Adapter, opts)
	if err != nil {
		if spec.Placement != nil || spec.IntoHandle != nil {
			if placement := spec.Backend.Roles().Placement; placement != nil && place != nil {
				if closeErr := (*placement).Close(ctx, *place); closeErr != nil {
					err = errors.Join(err, fmt.Errorf("close failed placement: %w", closeErr))
				}
			}
		}
		return nil, err
	}
	return handle, nil
}

func registerSpawnedTabAgent(ctx context.Context, thisHost hosts.Here, db *store.Store, agents *server.Waiters, now time.Time, spec types.TabSpawnSpec, key string, handle types.BackendHandle, thinking types.ThinkingLevel) (orchd.SpawnCreatedAgent, error) {
	// ONE writer for one record (2.1). This states every axis the agent has: harness, plexer, handle,
	// space, model, worktree, holder, process, because a second writer filling in the rest is how the
	// two came to disagree about which record was authoritative.
	process, err := spec.Backend.Process().Running(ctx, handle)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	// The pane opened on this machine, so its process runs on this host.
	host, err := thisHost.Identity()
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	readOnly := spec.Launch.Workers.ReadOnly
	extension := spec.Launch.Extension
	backendID := string(spec.Backend.ID())
	handleText := fmt.Sprint(handle)
	project := spec.Project
	thinkingValue := thinking
	_, err = registration.RegisterSpawnedAgent(ctx, thisHost, db, types.SpawnRegistration{
		Form:      spec.Form,
		Extension: orchd.Some(extension),
		Key:       key, HarnessID: spec.AdapterId, BackendID: orchd.Some(backendID), Placed: spec.Backend.Roles().PlacementInventory != nil,
		Handle: orchd.Some(handleText), Cwd: spec.Cwd, Project: orchd.Some(project), Name: spec.Name, Model: spec.Model, Thinking: orchd.Some(thinkingValue), Space: spec.Space.Value,
		Spawner:  spec.Spawner,
		Owner:    spec.Owner.Value,
		Worktree: spec.Worktree,
		ReadOnly: readOnly,
		Worker:   spec.Launch.Worker,
		Lane:     spec.Lane,
		Process:  orchd.HostedProcess{Host: host.Id, Pid: process.Pid, StartToken: process.StartToken},
		Now:      orchd.Some(types.Millis(now)),
	})
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	agents.Changed(key)
	var branch orchd.Optional[string]
	if spec.Worktree != nil {
		branch = orchd.Some(spec.Worktree.Branch)
	}
	return orchd.SpawnCreatedAgent{Key: key, Handle: fmt.Sprint(handle), Name: spec.Name, Cwd: spec.Cwd, Branch: branch}, nil
}

// SpawnOneIntoTab launches one agent into a tab and registers it, waking the requests on agents that wait for it.
func SpawnOneIntoTab(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, agents *server.Waiters, services types.DaemonContext, spec types.TabSpawnSpec) (orchd.SpawnCreatedAgent, error) {
	orchDir := services.OrchDir
	fleet, err := admission.LiveFleetOf(ctx, db, book)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	if err := policy.AssertNameFree(fleet.Views, fleet.Presence, spec.Name, spec.Space); err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	key, err := chooseSpawnKey(spec)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	env := spec.Env
	if env == nil {
		env = SpawnEnv(orchDir, key, spec.Adapter, &spec.Form, spec.Launch)
	}
	if !spec.Thinking.Set {
		return orchd.SpawnCreatedAgent{}, fmt.Errorf("spawn requires a resolved thinking level for %s", spec.Name)
	}
	thinking := spec.Thinking.Value
	terminal, err := spec.PrepareTerminal(ctx, spec.Adapter, spawnOptsOf(orchDir, spec, key, env, thinking))
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	launched, err := launchTabAgent(ctx, spec, orchDir, key, env, thinking, terminal)
	if err != nil {
		if terminal != nil {
			terminal.Abandon()
		}
		return orchd.SpawnCreatedAgent{}, err
	}
	created, err := registerSpawnedTabAgent(ctx, thisHost, db, agents, services.Now(), spec, key, launched, thinking)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	if terminal != nil {
		if err := terminal.Adopt(ctx); err != nil {
			return orchd.SpawnCreatedAgent{}, err
		}
	}
	return created, nil
}

// chooseSpawnKey returns the key a spawn names, or a freshly minted one when it names none.
func chooseSpawnKey(spec types.TabSpawnSpec) (string, error) {
	if spec.Key.Set {
		return spec.Key.Value, nil
	}
	return shared.MintAgentId()
}

// launchTabAgent launches the agent's backend handle in the place its spawn resolves, with a terminal's program when it has one.
func launchTabAgent(ctx context.Context, spec types.TabSpawnSpec, orchDir types.OrchDir, key string, env map[string]string, thinking types.ThinkingLevel, terminal *types.PreparedTerminal) (types.BackendHandle, error) {
	launchEnv := tabLaunchEnv(env, terminal)
	place, err := resolveSpawnPlace(ctx, spec, launchEnv)
	if err != nil {
		return nil, err
	}
	opts := spawnOptsOf(orchDir, spec, key, launchEnv, thinking)
	if terminal != nil {
		opts.Program = terminal.Program
	}
	return launchSpawnBackend(ctx, spec, opts, place)
}

// tabLaunchEnv is the environment a tab launch runs with: the agent's own, plus the terminal's when it has one.
func tabLaunchEnv(env map[string]string, terminal *types.PreparedTerminal) map[string]string {
	if terminal == nil {
		return env
	}
	launchEnv := map[string]string{}
	for name, value := range env {
		launchEnv[name] = value
	}
	for name, value := range terminal.Env {
		launchEnv[name] = value
	}
	return launchEnv
}

// tileAgentIntoGroup adds one agent to a group at the spot the planner picks for it against the
// group's live geometry. This is the whole of `orch tile`, and growing a fleet is tiling one agent
// at a time: the balance only holds while every agent is placed by the same planner reading the same layout.
func tileAgentIntoGroup(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, agents *server.Waiters, services types.DaemonContext, spec types.TabSpawnSpec, firstSplit types.TileFirstSplit, role types.GroupLayoutRole[types.BackendHandle]) (orchd.SpawnCreatedAgent, error) {
	placement, err := backends.NextTilePlacement(ctx, role, types.GroupId(spec.Group), firstSplit)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	spec.Placement = &placement
	return SpawnOneIntoTab(ctx, thisHost, db, book, agents, services, spec)
}

// agentWorkspace is where one agent works: its own worktree when the launch asked for one.
type agentWorkspace struct {
	Cwd      string
	Worktree *types.AgentWorktree
}

// PrepareWorkspace makes the agent's workspace and has its harness trust it. A worktree is a
// directory no harness has seen, so every launch path comes through here.
func PrepareWorkspace(ctx context.Context, proc Process, from string, intent *worktrees.WorktreeIntent, name string, adapter types.AgentAdapter) (agentWorkspace, error) {
	workspace := agentWorkspace{Cwd: from}
	if intent != nil {
		placed, err := worktrees.CreateAgentWorktree(ctx, proc.Getenv, *intent, from, name, proc.Exec, proc.Runner)
		if err != nil {
			return agentWorkspace{}, err
		}
		worktree := placed.Worktree
		workspace = agentWorkspace{Cwd: placed.Cwd, Worktree: &worktree}
	}
	if adapter.WorkspaceTrust != nil {
		if err := adapter.WorkspaceTrust.PreTrustWorkspace(workspace.Cwd); err != nil {
			return agentWorkspace{}, err
		}
	}
	return workspace, nil
}

// DiscardUnusedWorkspace takes back a worktree whose agent never came up, so a retry can use the name.
func DiscardUnusedWorkspace(ctx context.Context, proc Process, logger types.Logger, intent *worktrees.WorktreeIntent, worktree *types.AgentWorktree) {
	if intent == nil || worktree == nil {
		return
	}
	worktrees.DiscardFreshWorktree(ctx, proc.Getenv, *worktree, intent.Config, func(message string) {
		logger.Warn("spawn.worktree-discard-failed", orchlog.Text("message", message))
	}, proc.Runner)
}

// PlacementOf is where a launch's agents land in a group.
type PlacementOf struct {
	Space     orchd.Optional[string]
	Workspace orchd.Optional[string]
	Group     string
}

// placeAgent tiles one of this launch's named agents, in its own worktree when asked, on the policy
// its launch was prepared with.
func placeAgent(ctx context.Context, proc Process, packageRoot string, db *store.Store, book *presence.Book, agents *server.Waiters, services types.DaemonContext, settings SpawnSettings, plan LocalSpawnAgentPlan, launch types.LaunchPolicy, place PlacementOf, backend types.Backend[types.BackendHandle], self admission.CallerSelf, role types.GroupLayoutRole[types.BackendHandle], prepareTerminal types.TerminalPreparer) (orchd.SpawnCreatedAgent, error) {
	name := plan.Name
	adapter, err := admission.ResolveAdapterOrDie(plan.Adapter, packageRoot, book)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	workspace, err := PrepareWorkspace(ctx, proc, settings.Cwd, settings.Worktree, name, adapter)
	if err != nil {
		return orchd.SpawnCreatedAgent{}, err
	}
	projectDir, err := project.ProjectDirectory(ctx, db, self.Id, settings.Cwd)
	if err != nil {
		DiscardUnusedWorkspace(ctx, proc, services.Logger, settings.Worktree, workspace.Worktree)
		return orchd.SpawnCreatedAgent{}, err
	}
	thinking := plan.Thinking
	group := place.Group
	form := plan.Form
	created, err := tileAgentIntoGroup(ctx, book.Here(), db, book, agents, services, types.TabSpawnSpec{
		PrepareTerminal: prepareTerminal,
		Backend:         backend,
		Adapter:         adapter,
		AdapterId:       plan.Adapter,
		Form:            form,
		Name:            name,
		Cwd:             workspace.Cwd,
		Project:         projectDir,
		Space:           place.Space,
		Workspace:       place.Workspace,
		Group:           group,
		Model:           plan.Model,
		Thinking:        orchd.Some(thinking),
		Launch:          launch,
		Worktree:        workspace.Worktree,
		Lane:            settings.Lane,
		Spawner:         self.Id,
		Owner:           self.Id,
	}, settings.Tiling.FirstSplit, role)
	if err != nil {
		DiscardUnusedWorkspace(ctx, proc, services.Logger, settings.Worktree, workspace.Worktree)
		return orchd.SpawnCreatedAgent{}, err
	}
	return created, nil
}

// GrowFleetIntoGroup fills a group with named agents, each on the policy its launch was prepared
// with. An agent that fails to come up is named and the rest still launch: a fleet short one worker
// beats no fleet.
func GrowFleetIntoGroup(ctx context.Context, proc Process, packageRoot string, db *store.Store, book *presence.Book, agents *server.Waiters, services types.DaemonContext, settings SpawnSettings, place PlacementOf, launches map[string]types.LaunchPolicy, backend types.Backend[types.BackendHandle], names []string, self admission.CallerSelf, role types.GroupLayoutRole[types.BackendHandle], notes *SpawnNotes, prepareTerminal types.TerminalPreparer) []orchd.SpawnCreatedAgent {
	logger := services.Logger
	created := []orchd.SpawnCreatedAgent{}
	for _, name := range names {
		var plan *SpawnAgentPlan
		for i := range settings.Agents {
			if settings.Agents[i].Name == name {
				plan = &settings.Agents[i]
				break
			}
		}
		launch, haveLaunch := launches[name]
		if plan == nil || !haveLaunch {
			logger.Warn("spawn.plan-missing", orchlog.Text("name", name))
			continue
		}
		local, err := LocalAgentPlan(*plan)
		var agent orchd.SpawnCreatedAgent
		if err == nil {
			agent, err = placeAgent(ctx, proc, packageRoot, db, book, agents, services, settings, local, launch, place, backend, self, role, prepareTerminal)
		}
		if err != nil {
			message := err.Error()
			logger.Warn("spawn.place-failed", orchlog.Text("backend", string(backend.ID())), orchlog.Text("name", name), orchlog.Text("error", message))
			notes.Push("warning: could not place agent " + name + ": " + message)
			continue
		}
		created = append(created, agent)
	}
	return created
}

// FindGroupInSpace finds a tab by id or label in the target space, for `spawn --tab <existing>`.
// `group.workspace` is the PLEXER's coordinate, so the match is against the workspace this spawn
// resolved, never against orch's space id (E10). With no coordinate resolved, any group carrying the
// label is the one meant.
func FindGroupInSpace(ctx context.Context, backend types.Backend[types.BackendHandle], workspace orchd.Optional[string], target string) (*orchd.BackendGroup, error) {
	home := backend.Roles().GroupHome
	if home == nil {
		return nil, nil
	}
	groups, err := (*home).List(ctx)
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		named := group.Id == target || (group.Label.Set && group.Label.Value == target)
		inSpace := !group.Workspace.Set || !workspace.Set || group.Workspace.Value == workspace.Value
		if named && inSpace {
			found := group
			return &found, nil
		}
	}
	return nil, nil
}

// SpawnBackendSettings is the part of a spawn's settings that picks its backend.
type SpawnBackendSettings struct {
	Backend       string
	Space         string
	BackendChosen bool
}

// SpawnBackend picks where the fleet runs. That is placement, never identity (Rule 11). Inside a
// plexer the fleet lands beside the caller. A plexer the human chose, `--plexer` or `settings.json`,
// opens its own home, and that opening is what the human grants. Outside every plexer, with none
// chosen, the default is headless: a plexer orch only probed is a window nobody asked for.
func SpawnBackend(ctx context.Context, backends *registry.Registry, logger types.Logger, settings SpawnBackendSettings, callerPlexer orchd.Optional[string], notes *SpawnNotes) (types.Backend[types.BackendHandle], error) {
	backendValue, err := backends.ResolveBackend(ctx, registry.ResolveBackendOptions{Configured: orchd.Some(settings.Backend)})
	if err != nil {
		return nil, err
	}
	backend, err := registry.AgentBackend(ctx, backendValue)
	if err != nil {
		return nil, err
	}
	if backend.Roles().GroupHome == nil || settings.Space != "" {
		return backend, nil
	}
	if callerPlexer == orchd.Some(string(backend.ID())) {
		return backend, nil
	}
	if settings.BackendChosen && backend.Roles().SpaceHome != nil {
		return backend, nil
	}
	id := string(backend.ID())
	reason := "no backend was chosen"
	if settings.BackendChosen {
		reason = id + " cannot open a space of its own"
	}
	logger.Warn("spawn.headless-fallback", orchlog.Text("backend", id), orchlog.Bool("chosen", settings.BackendChosen))
	notes.Push("orch is not running inside " + id + " and " + reason + " - spawning headless. " +
		"Pass --plexer " + id + " or set defaults.backend to open a " + id + " home for these agents (the user grants it)," +
		" or --space <space> to place them in an open space.")
	headless, err := backends.Backend(types.BackendIdHeadless)
	if err != nil {
		return nil, err
	}
	return registry.AgentBackend(ctx, headless)
}
