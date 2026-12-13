// Package tabs handles the tabs of the caller's plexer.
package tabs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/resolve"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/groups"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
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
func credentialOf(caller *orchd.Caller) (orchd.Caller, error) {
	if caller == nil {
		return orchd.Caller{}, fmt.Errorf("a tab verb names its caller; this request carried no credential")
	}
	return *caller, nil
}

func selfSpace(ctx context.Context, db *store.Store, caller orchd.Caller) (string, types.CallerKind, *string, error) {
	self, err := identity.SelfIdentityOf(ctx, db, caller)
	if err != nil {
		return "", "", nil, err
	}
	kind, err := authority.CallerKindOf(ctx, db, caller)
	if err != nil {
		return "", "", nil, err
	}
	if self == nil {
		return "", kind, nil, nil
	}
	space, err := identity.SpaceOfAgent(ctx, db, self.ID)
	return self.ID, kind, space, err
}

// CallerCoordinate returns the plexer coordinate holding the caller's recorded place, or null for a caller in no place this plexer still lists.
func CallerCoordinate(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], caller orchd.Caller) (*string, error) {
	id, _, _, err := selfSpace(ctx, state.Store.Get(), caller)
	if err != nil || id == "" {
		return nil, err
	}
	view, err := state.Store.Get().AgentView(ctx, id)
	if err != nil || view == nil || view.Environment.Plexer == nil || string(backend.ID()) != *view.Environment.Plexer || view.Environment.Handle == nil {
		return nil, err
	}
	inventory := backend.PlacementInventory()
	if inventory == nil {
		return nil, nil
	}
	return (*inventory).CoordinateOf(ctx, types.PlacedHandle(*view.Environment.Handle))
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
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	if len(candidates) > 1 {
		state.Services.Logger.Error("tabs.ambiguous", map[string]types.LogValue{"target": jsonValue(target), "candidates": jsonValue(candidateIds(candidates))}, nil)
		refusalCandidates := make([]types.AmbiguousCandidate, 0, len(candidates))
		for _, candidate := range candidates {
			name := candidate.Id
			if candidate.Label != nil {
				name = *candidate.Label
			}
			refusalCandidates = append(refusalCandidates, types.AmbiguousCandidate{Key: candidate.Id, Name: &name})
		}
		return orchd.BackendGroup{}, refusal.AmbiguousTargetRefusal(target, refusalCandidates)
	}
	credential, err := credentialOf(caller)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	resolved, err := resolve.ResolveLifecycleEntity(ctx, state, wire.ResolveLifecycleParams{Caller: credential, Target: target})
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	plexer := resolved.Entity.Backend
	if resolved.View != nil && resolved.View.Environment.Plexer != nil {
		plexer = resolved.View.Environment.Plexer
	}
	if plexer != nil && *plexer != string(backend.ID()) {
		return orchd.BackendGroup{}, fmt.Errorf("Target %q belongs to backend %s.", target, *plexer)
	}
	place, err := resolved.Place.AsLifecyclePlace1()
	if err == nil {
		return orchd.BackendGroup{}, fmt.Errorf("%s runs on host %s, so no tab on this machine holds it", target, place.Host)
	}
	here, err := processplace.PlaceHere(ctx, state.Store.Get(), resolved.Key)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	groupAction, _ := json.Marshal(map[string]string{"kind": "group"})
	var paneAction orchd.PaneAction
	if err := json.Unmarshal(groupAction, &paneAction); err != nil {
		return orchd.BackendGroup{}, err
	}
	outcome, err := handlers.PaneHere(ctx, state, here, paneAction)
	if err != nil {
		return orchd.BackendGroup{}, err
	}
	var result map[string]json.RawMessage
	encoded, err := json.Marshal(outcome)
	if err != nil || json.Unmarshal(encoded, &result) != nil {
		return orchd.BackendGroup{}, fmt.Errorf("invalid pane result")
	}
	var outcomeKind string
	_ = json.Unmarshal(result["kind"], &outcomeKind)
	var groupID string
	_ = json.Unmarshal(result["group"], &groupID)
	if outcomeKind == "done" {
		for _, group := range groupsInHome {
			if group.Id == groupID {
				return group, nil
			}
		}
	}
	return orchd.BackendGroup{}, fmt.Errorf("No group found for target %q.", target)
}

// AssertGroupAgentsOwned refuses a group-wide mutation while any pane in the group belongs to another holder.
func AssertGroupAgentsOwned(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], caller orchd.Caller, group string, steal bool) error {
	if steal {
		return nil
	}
	db := state.Store.Get()
	selfID, selfKind, selfSpace, err := selfSpace(ctx, db, caller)
	if err != nil {
		return err
	}
	handles := make(map[string]struct{})
	if inventory := backend.PlacementInventory(); inventory != nil {
		panes, err := (*inventory).List(ctx)
		if err != nil {
			return err
		}
		for _, pane := range panes {
			if pane.Group != nil && *pane.Group == group {
				handles[fmt.Sprint(pane.Handle)] = struct{}{}
			}
		}
	}
	views, err := db.AgentViews(ctx)
	if err != nil {
		return err
	}
	for _, view := range views {
		if view.EndedAt != nil || view.HeldBy == nil || view.Environment.Handle == nil {
			continue
		}
		if _, exists := handles[*view.Environment.Handle]; !exists {
			continue
		}
		holder := view.HeldBy.OrchId
		owns := holder == selfID || (selfKind == types.CallerKindOperator && shared.SameSpace(view.Environment.Space, selfSpace))
		if !owns {
			return fmt.Errorf("Group %s holds agent %s owned by %s. Use --steal to override.", group, view.Id, holder)
		}
	}
	return nil
}

func listTabs(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], caller orchd.Caller, all bool) (tabResult, error) {
	groupsInHome, err := home.List(ctx)
	if err != nil {
		return tabResult{}, err
	}
	var coordinate *string
	if !all {
		coordinate, err = CallerCoordinate(ctx, state, backend, caller)
		if err != nil {
			return tabResult{}, err
		}
	}
	if coordinate != nil {
		filtered := make([]orchd.BackendGroup, 0, len(groupsInHome))
		for _, group := range groupsInHome {
			if group.Workspace != nil && *group.Workspace == *coordinate {
				filtered = append(filtered, group)
			}
		}
		groupsInHome = filtered
	}
	return tabResultOf(map[string]any{"kind": "list", "tabs": groupsInHome})
}

func newTab(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], caller orchd.Caller, action orchd.TabAction1) (tabResult, error) {
	var coordinate *string
	if action.Space == nil {
		value, err := CallerCoordinate(ctx, state, backend, caller)
		if err != nil {
			return tabResult{}, err
		}
		if value == nil {
			return tabResult{}, fmt.Errorf("Not inside a plexer home, so the tab has nowhere to open. Pass --space <space>.")
		}
		coordinate = value
	} else {
		listed, err := handlers.SpaceListing(ctx, state.Store.Get(), *action.Space, string(backend.ID()))
		if err != nil {
			return tabResult{}, err
		}
		if listed.Home == nil {
			return tabResultOf(map[string]any{"kind": "answer", "reason": "no-environment-role", "text": listed.Name + " has no home in this environment; tab new does not apply."})
		}
		coordinate = listed.Home
	}
	created, err := home.Create(ctx, types.CreateGroupRequest{Workspace: coordinate, Cwd: action.Cwd, Label: action.Label})
	if err != nil {
		return tabResult{}, err
	}
	if placement := backend.Placement(); placement != nil {
		if err := (*placement).Close(ctx, created.RootHandle); err != nil {
			return tabResult{}, err
		}
	}
	return tabResultOf(map[string]any{"kind": "created", "group": created.Group, "rootHandle": fmt.Sprint(created.RootHandle)})
}

// TabVerb performs one tab verb on the caller's plexer, the one settings name.
func TabVerb(ctx context.Context, state *server.DaemonState, params wire.TabParams) (tabResult, error) {
	settings, err := server.InstallSettings(ctx, state)
	if err != nil {
		return tabResult{}, err
	}
	backend, err := spawn.SelectBackend(nil, settings)
	if err != nil {
		return tabResult{}, err
	}
	homePointer := backend.GroupHome()
	if homePointer == nil || *homePointer == nil {
		return tabResultOf(map[string]any{"kind": "answer", "reason": "no-environment-role", "text": "this environment does not provide groups"})
	}
	caller := params.Caller
	actionData, err := json.Marshal(params.Action)
	if err != nil {
		return tabResult{}, err
	}
	var action struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(actionData, &action); err != nil {
		return tabResult{}, err
	}
	home := *homePointer
	switch action.Kind {
	case "list":
		var listAction orchd.TabAction0
		if err := json.Unmarshal(actionData, &listAction); err != nil {
			return tabResult{}, err
		}
		credential, err := credentialOf(caller)
		if err != nil {
			return tabResult{}, err
		}
		return listTabs(ctx, state, backend, home, credential, listAction.All)
	case "new":
		var newAction orchd.TabAction1
		if err := json.Unmarshal(actionData, &newAction); err != nil {
			return tabResult{}, err
		}
		credential, err := credentialOf(caller)
		if err != nil {
			return tabResult{}, err
		}
		return newTab(ctx, state, backend, home, credential, newAction)
	case "rename", "close", "focus":
		var target string
		switch action.Kind {
		case "rename":
			var a orchd.TabAction2
			if err := json.Unmarshal(actionData, &a); err != nil {
				return tabResult{}, err
			}
			target = a.Target
		case "close":
			var a orchd.TabAction3
			if err := json.Unmarshal(actionData, &a); err != nil {
				return tabResult{}, err
			}
			target = a.Target
		case "focus":
			var a orchd.TabAction4
			if err := json.Unmarshal(actionData, &a); err != nil {
				return tabResult{}, err
			}
			target = a.Target
		}
		group, err := ResolveTabFor(ctx, state, backend, home, caller, target)
		if err != nil {
			return tabResult{}, err
		}
		credential, err := credentialOf(caller)
		if err != nil {
			return tabResult{}, err
		}
		if err := AssertGroupAgentsOwned(ctx, state, backend, credential, group.Id, params.Steal != nil && *params.Steal); err != nil {
			return tabResult{}, err
		}
		switch action.Kind {
		case "rename":
			var a orchd.TabAction2
			_ = json.Unmarshal(actionData, &a)
			if err := home.Rename(ctx, group.Id, a.Label); err != nil {
				return tabResult{}, err
			}
		case "close":
			if err := home.Close(ctx, group.Id); err != nil {
				return tabResult{}, err
			}
		case "focus":
			if err := home.Focus(ctx, group.Id); err != nil {
				return tabResult{}, err
			}
		}
		return tabResultOf(map[string]any{"kind": "done", "tab": map[string]any{"id": group.Id, "label": group.Label}})
	default:
		return tabResult{}, fmt.Errorf("unknown tab action %s", action.Kind)
	}
}

func tabResultOf(value any) (tabResult, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return tabResult{}, err
	}
	var result tabResult
	if err := json.Unmarshal(encoded, &result); err != nil {
		return tabResult{}, err
	}
	return result, nil
}
func jsonValue(value any) json.RawMessage { result, _ := json.Marshal(value); return result }
func candidateIds(candidates []orchd.BackendGroup) []string {
	ids := make([]string, len(candidates))
	for i, candidate := range candidates {
		ids[i] = candidate.Id
	}
	return ids
}

var _ = commands.CallerSelf
var _ = self.CallerSelf
