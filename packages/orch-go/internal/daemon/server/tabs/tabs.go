// Package tabs handles the tabs of the caller's plexer.
package tabs

import (
	"context"

	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/groups"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type tabResult = wire.TabResult

// credentialOf returns the credential a tab verb acts for.
func decodeTabAction[T any](decode func() (T, error), caller *orchd.Caller) (T, orchd.Caller, error) {
	action, err := decode()
	if err != nil {
		var zero T
		return zero, orchd.Caller{}, err
	}
	credential, err := credentialOf(caller)
	return action, credential, err
}

func credentialOf(caller *orchd.Caller) (orchd.Caller, error) {
	if caller == nil {
		return orchd.Caller{}, fmt.Errorf("a tab verb names its caller; this request carried no credential")
	}
	return *caller, nil
}

func selfSpace(ctx context.Context, db *store.Store, caller orchd.Caller) (types.AgentId, types.CallerKind, orchd.Optional[string], error) {
	self, err := selfid.SelfIdentityOf(ctx, db, caller)
	if err != nil {
		return "", "", orchd.Optional[string]{}, err
	}
	kind, err := authority.CallerKindOf(ctx, db, caller)
	if err != nil {
		return "", "", orchd.Optional[string]{}, err
	}
	if self == nil {
		return "", kind, orchd.Optional[string]{}, nil
	}
	space, err := selfid.SpaceOfAgent(ctx, db, string(self.ID))
	return self.ID, kind, space, err
}

// CallerCoordinate returns the plexer coordinate holding the caller's recorded place, or null for a caller in no place this plexer still lists.
func callerCoordinate(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], caller orchd.Caller) (orchd.Optional[string], error) {
	id, _, _, err := selfSpace(ctx, state.Store.Get(), caller)
	if err != nil || id == "" {
		return orchd.Optional[string]{}, err
	}
	view, err := state.Store.Get().AgentView(ctx, id)
	if err != nil || view == nil || !view.Environment.Plexer.Set || string(backend.ID()) != view.Environment.Plexer.Value || !view.Environment.Handle.Set {
		return orchd.Optional[string]{}, err
	}
	inventory := backend.Roles().PlacementInventory
	if inventory == nil {
		return orchd.Optional[string]{}, nil
	}
	return (*inventory).CoordinateOf(ctx, types.PlacedHandle(view.Environment.Handle.Value))
}

// ResolveTabFor returns a tab by id or label, else the tab holding the pane of the agent so named.
func ResolveTabFor(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], caller *orchd.Caller, target string) (orchd.BackendGroup, error) {
	groupsInHome, err := home.List(ctx)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	if len(groupsInHome) == 0 {
		return orchd.BackendGroup{}, fmt.Errorf("No groups available.")
	}
	candidates := groups.GroupsNamed(groupsInHome, target)
	if len(candidates) > 0 {
		return pickNamedTab(state, target, candidates)
	}
	credential, err := credentialOf(caller)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	resolved, err := handlers.ResolveLifecycleEntity(ctx, state, wire.ResolveLifecycleParams{Caller: credential, Target: target})
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	if err := assertTargetOnPlexer(resolved, backend, target); err != nil {
		return orchd.BackendGroup{}, err
	}
	place, err := resolved.Place.AsHost()
	if err == nil {
		return orchd.BackendGroup{}, fmt.Errorf("%s runs on host %s, so no tab on this machine holds it", target, place.Host)
	}
	return findTabByPane(ctx, state, resolved.Key, groupsInHome, target)
}

// pickNamedTab returns the one tab a target names, and refuses the target when more than one tab carries its name.
func pickNamedTab(state *server.DaemonState, target string, candidates []orchd.BackendGroup) (orchd.BackendGroup, error) {
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	state.Services.Logger.Error("tabs.ambiguous", orchlog.Text("target", target), orchlog.Texts("candidates", candidateIds(candidates)))
	return orchd.BackendGroup{}, refusal.AmbiguousTargetRefusal(target, groups.AmbiguousGroups(candidates))
}

// assertTargetOnPlexer refuses a target that belongs to a plexer other than the one the tab verb acts on.
func assertTargetOnPlexer(resolved wire.ResolveLifecycleResult, backend types.Backend[types.BackendHandle], target string) error {
	plexer := resolved.Entity.Backend
	if resolved.View != nil && resolved.View.Environment.Plexer.Set {
		plexer = resolved.View.Environment.Plexer
	}
	if plexer.Set && plexer.Value != string(backend.ID()) {
		return fmt.Errorf("Target %q belongs to backend %s.", target, plexer.Value)
	}
	return nil
}

// findTabByPane asks the pane holding the target for its tab, and returns that tab from the home's list.
func findTabByPane(ctx context.Context, state *server.DaemonState, key string, groupsInHome []orchd.BackendGroup, target string) (orchd.BackendGroup, error) {
	here, err := processplace.PlaceHere(ctx, state.Store.Get(), key)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	paneAction, err := orchd.NewPaneActionGroup(orchd.PaneActionGroup{Kind: orchd.Group})
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	outcome, err := handlers.PaneHere(ctx, state, here, paneAction)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	outcomeKind, err := outcome.Kind()
	if err != nil {
		return orchd.BackendGroup{}, fmt.Errorf("invalid pane result")
	}
	if outcomeKind == orchd.PaneOutcomeKindDone {
		done, err := outcome.AsDone()
		if err != nil {
			return orchd.BackendGroup{}, fmt.Errorf("invalid pane result")
		}
		var groupID string
		if done.Group.Set {
			groupID = done.Group.Value
		}
		for _, group := range groupsInHome {
			if group.Id == groupID {
				return group, nil
			}
		}
	}
	return orchd.BackendGroup{}, fmt.Errorf("No group found for target %q.", target)
}

// AssertGroupAgentsOwned refuses a group-wide mutation while any pane in the group belongs to another holder.
func assertGroupAgentsOwned(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], caller orchd.Caller, group string, steal bool) error {
	if steal {
		return nil
	}
	db := state.Store.Get()
	selfID, selfKind, selfSpace, err := selfSpace(ctx, db, caller)
	if err != nil {
		return err
	}
	handles, err := paneHandlesInGroup(ctx, backend, group)
	if err != nil {
		return err
	}
	views, err := db.AgentViews(ctx)
	if err != nil {
		return err
	}
	for _, view := range views {
		if view.EndedAt.Set || view.HeldBy == nil || !view.Environment.Handle.Set {
			continue
		}
		if _, exists := handles[view.Environment.Handle.Value]; !exists {
			continue
		}
		if !ownsAgentView(view, selfID, selfKind, selfSpace) {
			return fmt.Errorf("Group %s holds agent %s owned by %s. Use --steal to override.", group, view.Id, view.HeldBy.OrchId)
		}
	}
	return nil
}

// paneHandlesInGroup returns the handles of the panes that belong to a group, by handle.
func paneHandlesInGroup(ctx context.Context, backend types.Backend[types.BackendHandle], group string) (map[string]struct{}, error) {
	handles := make(map[string]struct{})
	inventory := backend.Roles().PlacementInventory
	if inventory == nil {
		return handles, nil
	}
	panes, err := (*inventory).List(ctx)
	if err != nil {
		return nil, err
	}
	for _, pane := range panes {
		if pane.Group.Set && pane.Group.Value == group {
			handles[fmt.Sprint(pane.Handle)] = struct{}{}
		}
	}
	return handles, nil
}

// ownsAgentView reports whether the caller holds an agent, or is an operator in the agent's space.
func ownsAgentView(view orchd.AgentView, selfID types.AgentId, selfKind types.CallerKind, selfSpace orchd.Optional[string]) bool {
	return types.AgentId(view.HeldBy.OrchId) == selfID || (selfKind == orchd.CallerKindOperator && shared.SameSpace(view.Environment.Space, selfSpace))
}

func listTabs(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], caller orchd.Caller, all bool) (tabResult, error) {
	groupsInHome, err := home.List(ctx)
	if err != nil {
		return tabResult{}, err
	}
	var coordinate orchd.Optional[string]
	if !all {
		coordinate, err = callerCoordinate(ctx, state, backend, caller)
		if err != nil {
			return tabResult{}, err
		}
	}
	if coordinate.Set {
		filtered := make([]orchd.BackendGroup, 0, len(groupsInHome))
		for _, group := range groupsInHome {
			if group.Workspace.Set && group.Workspace.Value == coordinate.Value {
				filtered = append(filtered, group)
			}
		}
		groupsInHome = filtered
	}
	return orchd.NewTabResultList(orchd.TabResultList{Kind: orchd.TabResultListKindList, Tabs: groupsInHome})
}

func newTab(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], caller orchd.Caller, action orchd.TabActionNew) (tabResult, error) {
	var coordinate orchd.Optional[string]
	if !action.Space.Set {
		value, err := callerCoordinate(ctx, state, backend, caller)
		if err != nil {
			return tabResult{}, err
		}
		if !value.Set {
			return tabResult{}, fmt.Errorf("Not inside a plexer home, so the tab has nowhere to open. Pass --space <space>.")
		}
		coordinate = value
	} else {
		listed, err := handlers.SpaceListing(ctx, state.Store.Get(), action.Space.Value, backend.ID())
		if err != nil {
			return tabResult{}, err
		}
		if !listed.Home.Set {
			return orchd.NewTabResultAnswer(orchd.TabResultAnswer{Kind: orchd.TabResultAnswerKindAnswer, Reason: orchd.TabResultAnswerReasonNoEnvironmentRole, Text: listed.Name + " has no home in this environment; tab new does not apply."})
		}
		coordinate = listed.Home
	}
	created, err := home.Create(ctx, types.CreateGroupRequest{Workspace: coordinate, Cwd: action.Cwd, Label: action.Label})
	if err != nil {
		return tabResult{}, err
	}
	if placement := backend.Roles().Placement; placement != nil {
		if err := (*placement).Close(ctx, created.RootHandle); err != nil {
			return tabResult{}, err
		}
	}
	return orchd.NewTabResultCreated(orchd.TabResultCreated{Kind: orchd.TabResultCreatedKindCreated, Group: created.Group, RootHandle: fmt.Sprint(created.RootHandle)})
}

// TabVerb performs one tab verb on the caller's plexer, the one settings name.
func TabVerb(ctx context.Context, state *server.DaemonState, params wire.TabParams) (tabResult, error) {
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return tabResult{}, err
	}
	backend, err := spawn.SelectBackend(state.Backends, "", settings)
	if err != nil {
		return tabResult{}, err
	}
	homePointer := backend.Roles().GroupHome
	if homePointer == nil || *homePointer == nil {
		return orchd.NewTabResultAnswer(orchd.TabResultAnswer{Kind: orchd.TabResultAnswerKindAnswer, Reason: orchd.TabResultAnswerReasonNoEnvironmentRole, Text: "this environment does not provide groups"})
	}
	kind, err := params.Action.Kind()
	if err != nil {
		return tabResult{}, err
	}
	home := *homePointer
	switch kind {
	case orchd.TabActionKindList:
		return runListTabs(ctx, state, backend, home, params)
	case orchd.TabActionKindNew:
		return runNewTab(ctx, state, backend, home, params)
	case orchd.TabActionKindRename:
		return runRenameTab(ctx, state, backend, home, params)
	case orchd.TabActionKindClose:
		return runCloseTab(ctx, state, backend, home, params)
	case orchd.TabActionKindFocus:
		return runFocusTab(ctx, state, backend, home, params)
	default:
		return tabResult{}, fmt.Errorf("unknown tab action %s", kind)
	}
}

// runListTabs runs the list verb: the tabs in the caller's home, narrowed to its space unless all is asked.
func runListTabs(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], params wire.TabParams) (tabResult, error) {
	listAction, credential, err := decodeTabAction(params.Action.AsList, params.Caller)
	if err != nil {
		return tabResult{}, err
	}
	return listTabs(ctx, state, backend, home, credential, listAction.All)
}

// runNewTab runs the new verb: a tab opened in the caller's space, or in the space the verb names.
func runNewTab(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], params wire.TabParams) (tabResult, error) {
	newAction, credential, err := decodeTabAction(params.Action.AsNew, params.Caller)
	if err != nil {
		return tabResult{}, err
	}
	return newTab(ctx, state, backend, home, credential, newAction)
}

// runRenameTab runs the rename verb on the tab the verb names.
func runRenameTab(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], params wire.TabParams) (tabResult, error) {
	action, err := params.Action.AsRename()
	if err != nil {
		return tabResult{}, err
	}
	return changeTab(ctx, state, backend, home, params, action.Target, func(group orchd.BackendGroup) error {
		return home.Rename(ctx, group.Id, action.Label)
	})
}

// runCloseTab runs the close verb on the tab the verb names.
func runCloseTab(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], params wire.TabParams) (tabResult, error) {
	action, err := params.Action.AsClose()
	if err != nil {
		return tabResult{}, err
	}
	return changeTab(ctx, state, backend, home, params, action.Target, func(group orchd.BackendGroup) error {
		return home.Close(ctx, group.Id)
	})
}

// runFocusTab runs the focus verb on the tab the verb names.
func runFocusTab(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], params wire.TabParams) (tabResult, error) {
	action, err := params.Action.AsFocus()
	if err != nil {
		return tabResult{}, err
	}
	return changeTab(ctx, state, backend, home, params, action.Target, func(group orchd.BackendGroup) error {
		return home.Focus(ctx, group.Id)
	})
}

// changeTab resolves the named tab, refuses it when another holder owns an agent in it, then applies the change.
func changeTab(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], params wire.TabParams, target string, change func(orchd.BackendGroup) error) (tabResult, error) {
	group, err := ResolveTabFor(ctx, state, backend, home, params.Caller, target)
	if err != nil {
		return tabResult{}, err
	}
	credential, err := credentialOf(params.Caller)
	if err != nil {
		return tabResult{}, err
	}
	if err := assertGroupAgentsOwned(ctx, state, backend, credential, group.Id, params.Steal.Set && params.Steal.Value); err != nil {
		return tabResult{}, err
	}
	if err := change(group); err != nil {
		return tabResult{}, err
	}
	done := orchd.TabResultDone{Kind: orchd.TabResultDoneKindDone}
	done.Tab.Id = group.Id
	done.Tab.Label = group.Label
	return orchd.NewTabResultDone(done)
}

func candidateIds(candidates []orchd.BackendGroup) []string {
	ids := make([]string, len(candidates))
	for i, candidate := range candidates {
		ids[i] = candidate.Id
	}
	return ids
}
