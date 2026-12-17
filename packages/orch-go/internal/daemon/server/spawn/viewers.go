package spawn

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/project"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// viewerTab is the tab a viewer plan fills: an open one, or the label of one to open. Exactly one
// of the two is set.
type viewerTab struct {
	// Group is an open tab.
	Group *orchd.BackendGroup
	// Label names a tab to open.
	Label string
}

// viewerPlan is where the panes showing a spawn's agents open in the caller's plexer.
//
// An agent whose backend places nothing, on another host or held here, runs in a process orchd
// holds; the caller's plexer gets a place running `orch attach <agent>`. The plan is made before
// anything launches, so a full tab refuses the spawn instead of stranding agents that already
// started there with nowhere to show them.
type viewerPlan struct {
	Backend     types.Backend[types.BackendHandle]
	role        types.CommandPlacementRole[types.BackendHandle]
	groupHome   types.GroupHomeRole[types.BackendHandle]
	groupLayout types.GroupLayoutRole[types.BackendHandle]
	labeling    *types.LabelRole[types.BackendHandle]
	// workspace is the plexer coordinate the places open in, or nil when orch resolved none.
	workspace orchd.Optional[string]
	// tab is the tab to fill: an open one, or the label of one to open.
	tab        viewerTab
	firstSplit types.TileFirstSplit
}

// ViewerPlanRequest is what planning the viewer panes reads.
type ViewerPlanRequest struct {
	Services types.DaemonServices
	// Backends is the backends orchd composed.
	Backends *registry.Registry
	// Store is orchd's store, which records the homes the plexer opens.
	Store    *store.Store
	Settings SpawnSettings
	// Environment is where the caller is, as orch recorded it.
	Environment orchd.AgentEnvironment
	// Actor is the agent the caller resolved to, which asks for a new home; nil for one with no row.
	Actor orchd.Optional[string]
	// Guard returns the grant system for the global file's grant settings. It is called only when the
	// caller's plexer owes the fleet a new home.
	Guard func(ctx context.Context, grants types.GrantSettings) (types.Guard, error)
}

// viewerRoles are the roles of the caller's plexer that open and tile a pane running a command.
type viewerRoles struct {
	backend     types.Backend[types.BackendHandle]
	role        types.CommandPlacementRole[types.BackendHandle]
	groupHome   types.GroupHomeRole[types.BackendHandle]
	groupLayout types.GroupLayoutRole[types.BackendHandle]
	labeling    *types.LabelRole[types.BackendHandle]
}

// callerViewerRoles returns the caller's plexer when it can open a place running a command and
// fill a tab. A caller in no plexer, or in one without those roles, gets no pane.
func callerViewerRoles(ctx context.Context, backends *registry.Registry, environment orchd.AgentEnvironment) (*viewerRoles, error) {
	if !environment.Plexer.Set {
		return nil, nil
	}
	registered, ok := backends.GetBackend(types.BackendId(environment.Plexer.Value))
	if !ok {
		return nil, nil
	}
	backend, err := registry.AgentBackend(ctx, registered)
	if err != nil {
		return nil, err
	}
	role, groupHome, groupLayout := backend.Roles().CommandPlacement, backend.Roles().GroupHome, backend.Roles().GroupLayout
	if role == nil || groupHome == nil || groupLayout == nil {
		return nil, nil
	}
	return &viewerRoles{backend: backend, role: *role, groupHome: *groupHome, groupLayout: *groupLayout, labeling: backend.Roles().Labeling}, nil
}

// ViewerHost returns the host a spawn's agents run on: the linked host it names, else this one.
func ViewerHost(thisHost hosts.Here, settings SpawnSettings) (string, error) {
	if settings.Host != nil {
		return settings.Host.Name, nil
	}
	host, err := thisHost.Identity()
	if err != nil {
		return "", err
	}
	return host.Name, nil
}

// NeedsViewer reports whether an agent gets a pane: only a form that runs on a terminal has a
// screen to show. An `acp` agent's session is orchd's, and `orch attach`, `orch tail` and `orch
// peek` show it on demand. An agent bound for a linked host that asked for no form runs that host's default.
func NeedsViewer(plan SpawnAgentPlan) bool {
	form := plan.Form
	if !form.Set {
		form = plan.RequestedForm
	}
	return !form.Set || types.FormStdio(form.Value) == types.StdioKindTerminal
}

// PlanViewers plans the panes for this spawn, or returns nil when its agents sit in panes of their
// own, none of them has a screen, or nothing here can show them. It refuses the spawn when the tab
// cannot take them, by the cap the placed path enforces.
func PlanViewers(ctx context.Context, thisHost hosts.Here, request ViewerPlanRequest) (*viewerPlan, error) {
	services, settings, environment := request.Services, request.Settings, request.Environment
	if anyAgentInOwnPane(settings.Agents) {
		return nil, nil
	}
	shown := []SpawnAgentPlan{}
	for _, agent := range settings.Agents {
		if NeedsViewer(agent) {
			shown = append(shown, agent)
		}
	}
	if len(shown) == 0 {
		return nil, nil
	}
	roles, err := callerViewerRoles(ctx, request.Backends, environment)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		return nil, nil
	}
	backend := roles.backend
	daemonContext := types.DaemonContext{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger, Now: services.Now}
	callerPlexer := string(backend.ID())
	placement, err := ResolveSpawnPlacement(ctx, request.Store, types.SpawnPlacementRequest{
		Services: daemonContext, Backend: backend, Space: settings.Space, CallerPlexer: orchd.Some(callerPlexer), CallerHandle: environment.Handle,
		GrantNewHome: func() (types.GrantAction, error) {
			return grantViewerHome(ctx, request, backend)
		},
	})
	if err != nil {
		return nil, err
	}
	requested := int64(len(shown))
	// A tab the spawn names that is already open is filled as it is. A new tab names the host its
	// agents run on, as each pane does: the tab the spawn names, or else the first agent's name,
	// followed by `@<host>`.
	host, err := ViewerHost(thisHost, settings)
	if err != nil {
		return nil, err
	}
	first := shown[0].Name
	tabLabel := viewerLabel(settings.Tab.Else(first).Value, host)
	tab, err := resolveViewerTab(ctx, roles, placement.Workspace, settings, tabLabel, requested)
	if err != nil {
		return nil, err
	}
	return &viewerPlan{
		Backend: roles.backend, role: roles.role, groupHome: roles.groupHome, groupLayout: roles.groupLayout, labeling: roles.labeling,
		workspace: placement.Workspace, tab: tab, firstSplit: settings.Tiling.FirstSplit,
	}, nil
}

// anyAgentInOwnPane reports whether one of the agents sits in a pane of its own or has no screen to show.
func anyAgentInOwnPane(agents []SpawnAgentPlan) bool {
	return slices.ContainsFunc(agents, func(agent SpawnAgentPlan) bool {
		return agent.Backend.Roles().Placement != nil || !backendOffersOutput(agent.Backend)
	})
}

// backendOffersOutput reports whether a backend offers any stdio a viewer can show.
func backendOffersOutput(backend types.Backend[types.BackendHandle]) bool {
	return slices.ContainsFunc(backend.Offers(), func(stdio types.StdioKind) bool { return stdio != types.StdioKindNone })
}

// grantViewerHome asks whether the spawn's new space is granted, for the plexer that opens its home.
func grantViewerHome(ctx context.Context, request ViewerPlanRequest, backend types.Backend[types.BackendHandle]) (types.GrantAction, error) {
	current, err := request.Services.Settings.Current()
	if err != nil {
		return types.GrantAction{}, err
	}
	guard, err := request.Guard(ctx, current.Grants)
	if err != nil {
		return types.GrantAction{}, err
	}
	return admission.AssertNewSpaceGranted(ctx, request.Actor, request.Settings, backend, guard)
}

// resolveViewerTab returns the tab a spawn's panes fill: an open tab it names or shares a label with,
// or the label of a new one, after checking the tab has room for the panes.
func resolveViewerTab(ctx context.Context, roles *viewerRoles, workspace orchd.Optional[string], settings SpawnSettings, tabLabel string, requested int64) (viewerTab, error) {
	backend := roles.backend
	var named *orchd.BackendGroup
	if settings.Tab.Set {
		var err error
		named, err = FindGroupInSpace(ctx, backend, workspace, settings.Tab.Value)
		if err != nil {
			return viewerTab{}, err
		}
	}
	existing := named
	if existing == nil {
		var err error
		existing, err = FindGroupInSpace(ctx, backend, workspace, tabLabel)
		if err != nil {
			return viewerTab{}, err
		}
	}
	fleetSettings := types.OrchSettings{Fleet: settings.Fleet}
	if existing == nil {
		// The label always names a tab: the tab the spawn names, or the first shown agent's name.
		if err := admission.AssertTabCapacity(fleetSettings, tabLabel, 0, requested); err != nil {
			return viewerTab{}, err
		}
		return viewerTab{Label: tabLabel}, nil
	}
	layout, err := backends.ReadGroupLayout(ctx, roles.groupLayout, types.GroupId(existing.Id))
	if err != nil {
		return viewerTab{}, err
	}
	name := existing.Label.Else(existing.Id).Value
	if err := admission.AssertTabCapacity(fleetSettings, name, int64(len(layout.Placements)), requested); err != nil {
		return viewerTab{}, err
	}
	return viewerTab{Group: existing}, nil
}

// attachCommand is the command a viewer pane runs: the orch binary at entrypoint attaching to one agent.
func attachCommand(key string) ([]string, error) {
	entrypoint, err := util.Sibling(util.BinaryOrch)
	if err != nil {
		return nil, err
	}
	return []string{entrypoint, "attach", key}, nil
}

// ViewerContext is what opening the viewer panes needs.
type ViewerContext struct {
	OrchDir types.OrchDir
	Logger  types.Logger
	Cwd     string
	Notes   *SpawnNotes
}

// OpenViewers opens one place per started agent, each running `orch attach <agent>`. A pane that
// fails to open costs that pane only: the agent runs on regardless. It returns each agent's pane
// handle by agent id.
func OpenViewers(ctx context.Context, plan viewerPlan, where ViewerContext, host string, agents []orchd.SpawnCreatedAgent) map[string]string {
	logger, cwd, notes := where.Logger, where.Cwd, where.Notes
	panes := map[string]string{}
	// The pane's own orch reaches this machine's orchd, wherever the plexer server was started.
	env := map[string]string{"ORCH_DIR": string(where.OrchDir)}
	var group orchd.Optional[string]
	if plan.tab.Group != nil {
		group = orchd.Some(plan.tab.Group.Id)
	}
	for _, agent := range agents {
		command, err := attachCommand(agent.Key)
		var handle string
		if err == nil {
			handle, err = openViewer(ctx, plan, &group, cwd, env, command)
		}
		if err != nil {
			message := err.Error()
			logger.Warn("spawn.viewer-failed", orchlog.Text("backend", string(plan.Backend.ID())), orchlog.Text("name", agent.Name), orchlog.Text("error", message))
			notes.Push("warning: no pane shows " + agent.Name + ": " + message + ". orch attach " + agent.Name + " shows it.")
			continue
		}
		panes[agent.Key] = handle
		labelViewer(ctx, plan.labeling, logger, handle, viewerLabel(agent.Name, host))
	}
	return panes
}

// openViewer opens one pane running command and returns its handle. It sets group once a new tab
// is born.
func openViewer(ctx context.Context, plan viewerPlan, group *orchd.Optional[string], cwd string, env map[string]string, command []string) (string, error) {
	if !group.Set {
		// A new tab is born with a root place; the first pane is that place, never a split beside it.
		var label orchd.Optional[string]
		if plan.tab.Group == nil {
			label = orchd.Some(plan.tab.Label)
		}
		created, err := plan.groupHome.Create(ctx, types.CreateGroupRequest{Workspace: plan.workspace, Cwd: cwd, Label: label, Env: env})
		if err != nil {
			return "", err
		}
		root := created.RootHandle
		opened, err := plan.role.Open(ctx, types.CommandPlacementRequest[types.BackendHandle]{
			PlacementRequest: types.PlacementRequest[types.BackendHandle]{Cwd: cwd, Workspace: plan.workspace, Group: orchd.Some(created.Group.Id), Env: env},
			Command:          command, IntoHandle: &root,
		})
		if err != nil {
			if closeErr := plan.groupHome.Close(ctx, created.Group.Id); closeErr != nil {
				return "", errors.Join(err, fmt.Errorf("close failed group: %w", closeErr))
			}
			return "", err
		}
		*group = orchd.Some(created.Group.Id)
		return fmt.Sprint(opened.Handle), nil
	}
	tile, err := backends.NextTilePlacement(ctx, plan.groupLayout, types.GroupId(group.Value), plan.firstSplit)
	if err != nil {
		return "", err
	}
	opened, err := plan.role.Open(ctx, types.CommandPlacementRequest[types.BackendHandle]{
		PlacementRequest: types.PlacementRequest[types.BackendHandle]{Cwd: cwd, Workspace: plan.workspace, Group: *group, Split: orchd.Some(tile.Split), TargetHandle: tile.TargetHandle, Env: env},
		Command:          command,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprint(opened.Handle), nil
}

// InventoryTargets returns the plexer targets, or none when the backend has no inventory.
func InventoryTargets(ctx context.Context, backend types.Backend[types.BackendHandle]) ([]types.BackendTarget[types.BackendHandle], error) {
	inventory := backend.Roles().PlacementInventory
	if inventory == nil {
		return nil, nil
	}
	return (*inventory).List(ctx)
}

// LiveTabLabelsOf returns the labels of tabs on this plexer that hold an alive agent presence.
func LiveTabLabelsOf(ctx context.Context, backend types.Backend[types.BackendHandle], fleet admission.LiveFleet) (map[string]struct{}, error) {
	views := make([]project.AgentView, 0, len(fleet.Views))
	for _, view := range fleet.Views {
		var plexer, handle string
		if view.Environment.Plexer.Set {
			plexer = view.Environment.Plexer.Value
		}
		if view.Environment.Handle.Set {
			handle = view.Environment.Handle.Value
		}
		views = append(views, project.AgentView{ID: types.AgentId(view.Id), Handle: handle, Plexer: plexer})
	}
	states := make(map[string]string, len(fleet.Presence))
	for id, entry := range fleet.Presence {
		if entry != nil {
			states[id] = string(entry.Liveness)
		}
	}
	listed, err := InventoryTargets(ctx, backend)
	if err != nil {
		return nil, err
	}
	targets := make([]project.PlacementTarget, 0, len(listed))
	for _, target := range listed {
		targets = append(targets, project.PlacementTarget{Handle: fmt.Sprint(target.Handle), GroupLabel: target.GroupLabel})
	}
	return project.LiveTabLabels(string(backend.ID()), views, states, targets), nil
}

// viewerLabel is what a viewer's tab and pane are called here: the agent's name and the host it runs on.
func viewerLabel(name, host string) string { return name + "@" + host }

// labelViewer names the pane for the agent and the host it runs on, where the plexer labels places.
func labelViewer(ctx context.Context, labeling *types.LabelRole[types.BackendHandle], logger types.Logger, handle, label string) {
	if labeling == nil {
		return
	}
	if err := (*labeling).SetLabel(ctx, types.PlacedHandle(handle), label); err != nil {
		logger.Warn("spawn.viewer-label-failed", orchlog.Text("handle", handle), orchlog.Text("label", label), orchlog.Text("error", err.Error()))
	}
}
