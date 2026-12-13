package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/groups"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// groupOf is the group a pane is in, as its plexer lists it.
func groupOf(ctx context.Context, backend types.Backend, handle types.BackendHandle) (*string, error) {
	if backend.PlacementInventory == nil {
		return nil, nil
	}
	items, err := backend.PlacementInventory.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if fmt.Sprint(item.Handle) == fmt.Sprint(handle) {
			return item.Group, nil
		}
	}
	return nil, nil
}

// PaneNeed is what a verb needs of the agent's place: its input, which an environment holding the
// agent's terminal has with no pane, or a pane its plexer lists.
type PaneNeed string

const (
	PaneNeedInput PaneNeed = "input"
	PaneNeedPane  PaneNeed = "pane"
)

// paneTarget is the role a pane verb drives, with the route it drives it through.
type paneTarget struct {
	Role    any
	Handle  types.BackendHandle
	Backend types.Backend
}

// onPane does `act` with the role a pane verb drives, or answers why the verb does not apply. An
// environment that lists no panes has none to show, focus, zoom or move.
func onPane[T any](ctx context.Context, state *server.DaemonState, agent types.HereAgent, command string, need PaneNeed, roleOf func(backend types.Backend) (T, bool), act func(role T, handle types.BackendHandle, backend types.Backend) (*string, error)) (orchd.PaneOutcome, error) {
	db := dbOf(state)
	route, err := dispatch.ResolveTargetRoute(ctx, db, agent)
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	var role T
	hasRole := false
	if route != nil {
		role, hasRole = roleOf(route.Backend)
	}
	var pane any
	if route != nil && hasRole {
		pane = paneTarget{Role: role, Handle: route.Handle, Backend: route.Backend}
	}
	placed := route != nil && (need == PaneNeedInput || route.Backend.PlacementInventory != nil)
	view, err := db.AgentView(ctx, string(agent.ID))
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	name := string(agent.ID)
	if view != nil {
		name = view.Name
	}
	plan := control.PaneBoundary(name, command, pane, placed)
	if plan.Outcome == "answer" {
		return orchd.PaneOutcome{Kind: "answer", Reason: &plan.Reason, Text: &plan.Text}, nil
	}
	target, ok := plan.Role.(paneTarget)
	if !ok {
		return orchd.PaneOutcome{}, fmt.Errorf("pane boundary gave no role for %s", command)
	}
	acted, ok := target.Role.(T)
	if !ok {
		return orchd.PaneOutcome{}, fmt.Errorf("pane boundary gave the wrong role for %s", command)
	}
	group, err := act(acted, target.Handle, target.Backend)
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	handle := shared.DescribeHandle(fmt.Sprint(target.Handle))
	return orchd.PaneOutcome{Kind: "done", Handle: &handle, Group: group}, nil
}

// destinationGroup is the group a move lands in: one named by id or label, else the group of the
// agent so named, when that agent runs here: a pane on another host is in no group on this
// machine.
func destinationGroup(ctx context.Context, state *server.DaemonState, backend types.Backend, home types.GroupHomeRole, tab string) (string, error) {
	db := dbOf(state)
	listed, err := home.List(ctx)
	if err != nil {
		return "", err
	}
	candidates := groups.GroupsNamed(listed, tab)
	if len(candidates) > 1 {
		ambiguous := make([]types.AmbiguousCandidate, 0, len(candidates))
		for _, group := range candidates {
			name := group.ID
			if group.Label != nil {
				name = *group.Label
			}
			ambiguous = append(ambiguous, types.AmbiguousCandidate{Key: group.ID, Name: &name, Detail: nil})
		}
		return "", refusal.AmbiguousTargetRefusal(tab, ambiguous)
	}
	if len(candidates) == 1 {
		return candidates[0].ID, nil
	}
	key, err := links.NormalizeControlTarget(ctx, db, tab)
	if err != nil {
		return "", err
	}
	linked, err := linkedOf(ctx, db)
	if err != nil {
		return "", err
	}
	place, err := processplace.PlaceAgent(ctx, db, key, linked)
	if err != nil {
		return "", err
	}
	var group *string
	if namedAgent := processplace.HereOrNull(place); namedAgent != nil {
		pane, err := db.PaneOf(ctx, *namedAgent)
		if err != nil {
			return "", err
		}
		if pane.Handle != nil {
			group, err = groupOf(ctx, backend, pane.Handle)
			if err != nil {
				return "", err
			}
		}
	}
	if group == nil {
		return "", fmt.Errorf(`No group found for target "%s".`, tab)
	}
	return *group, nil
}

// placementBesides is where a pane should land in a group, ignoring the pane itself: a pane
// already in that group is never planned as its own split target.
func placementBesides(ctx context.Context, state *server.DaemonState, backend types.Backend, group string, mover types.BackendHandle) (shared.TilePlacement, error) {
	firstSplit := state.Services.Settings.Current().Tiling.FirstSplit
	if backend.GroupLayout == nil {
		return shared.OpeningPlacement(string(firstSplit)), nil
	}
	layout, err := backends.ReadGroupLayout(ctx, backend.GroupLayout, group)
	if err != nil {
		return shared.TilePlacement{}, err
	}
	kept := make([]shared.LayoutPlacement, 0, len(layout.Placements))
	for _, place := range layout.Placements {
		if fmt.Sprint(place.Handle) != fmt.Sprint(mover) {
			kept = append(kept, place)
		}
	}
	return shared.PlanTilePlacement(shared.BackendGroupLayout{Placements: kept, Rect: layout.Rect}, string(firstSplit)), nil
}

// movePane moves a pane to a group, or to a new one. The pane moved; the agent did not become
// another agent, so its handle interval closes and a new one opens.
func movePane(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction, home types.GroupHomeRole, handle types.BackendHandle, backend types.Backend) (*string, error) {
	var group *string
	if action.Tab != nil {
		destination, err := destinationGroup(ctx, state, backend, home, *action.Tab)
		if err != nil {
			return nil, err
		}
		group = &destination
	}
	// Default: land on the destination group's biggest pane so it stays balanced; an explicit
	// split wins.
	split := types.BackendSplitRight
	if action.Split != nil {
		split = types.BackendSplit(*action.Split)
	}
	var against types.BackendHandle
	if action.Split == nil && group != nil {
		placement, err := placementBesides(ctx, state, backend, *group, handle)
		if err != nil {
			return nil, err
		}
		split = types.BackendSplit(placement.Split)
		against = placement.TargetHandle
	}
	if err := home.Move(ctx, types.GroupMove{Handle: handle, Group: group, Split: split, Against: against, Label: action.Label}); err != nil {
		return nil, err
	}
	if err := dbOf(state).SetHandle(ctx, agent, time.Now().UnixMilli(), fmt.Sprint(handle)); err != nil {
		return nil, err
	}
	return group, nil
}

// PaneHere works the pane of an agent this orchd runs.
func PaneHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction) (orchd.PaneOutcome, error) {
	switch action.Kind {
	case "keys":
		return onPane(ctx, state, agent, "keys", PaneNeedInput, func(backend types.Backend) (types.AgentInputRole, bool) {
			return backend.AgentInput, backend.AgentInput != nil
		}, func(input types.AgentInputRole, handle types.BackendHandle, _ types.Backend) (*string, error) {
			return nil, input.SendKeys(ctx, handle, action.Keys)
		})
	case "focus":
		return onPane(ctx, state, agent, "focus", PaneNeedPane, func(backend types.Backend) (types.AgentInputRole, bool) {
			return backend.AgentInput, backend.AgentInput != nil
		}, func(input types.AgentInputRole, handle types.BackendHandle, _ types.Backend) (*string, error) {
			return nil, input.Focus(ctx, handle)
		})
	case "zoom":
		return onPane(ctx, state, agent, "zoom", PaneNeedPane, func(backend types.Backend) (types.ZoomRole, bool) {
			return backend.Zooming, backend.Zooming != nil
		}, func(zoom types.ZoomRole, handle types.BackendHandle, _ types.Backend) (*string, error) {
			return nil, zoom.SetZoom(ctx, handle, action.Mode)
		})
	case "label":
		return onPane(ctx, state, agent, "rename --pane", PaneNeedPane, func(backend types.Backend) (types.LabelRole, bool) {
			return backend.Labeling, backend.Labeling != nil
		}, func(labeling types.LabelRole, handle types.BackendHandle, _ types.Backend) (*string, error) {
			return nil, labeling.SetLabel(ctx, handle, action.Label)
		})
	case "move":
		return onPane(ctx, state, agent, "move", PaneNeedPane, func(backend types.Backend) (types.GroupHomeRole, bool) {
			return backend.GroupHome, backend.GroupHome != nil
		}, func(home types.GroupHomeRole, handle types.BackendHandle, backend types.Backend) (*string, error) {
			return movePane(ctx, state, agent, action, home, handle, backend)
		})
	case "group":
		return onPane(ctx, state, agent, "tab", PaneNeedPane, func(backend types.Backend) (types.PlacementInventoryRole, bool) {
			return backend.PlacementInventory, backend.PlacementInventory != nil
		}, func(_ types.PlacementInventoryRole, handle types.BackendHandle, backend types.Backend) (*string, error) {
			return groupOf(ctx, backend, handle)
		})
	default:
		return orchd.PaneOutcome{}, fmt.Errorf("unknown pane action %s", action.Kind)
	}
}

// PaneAnywhere answers `agent-pane`: work an agent's pane where it runs. A group read names a
// group on the agent's own host, so it is refused for an agent on another one: this machine's tabs
// do not hold it.
func PaneAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentPaneParams) (wire.AgentPaneResult, error) {
	key := params.Target
	return AtAgentHost(ctx, state, key, HostBranches[orchd.PaneOutcome]{
		Here: func(agent types.HereAgent) (orchd.PaneOutcome, error) {
			return PaneHere(ctx, state, agent, params.Action)
		},
		There: func(link types.LinkedHost, host orchd.HostIdentity) (orchd.PaneOutcome, error) {
			if params.Action.Kind == "group" {
				return orchd.PaneOutcome{}, fmt.Errorf("%s runs on host %s, so no tab on this machine holds it", key, host.Name)
			}
			driven, err := DriveOnHost(ctx, state, link, orchd.PeerDrive{Action: "pane", Key: key, Pane: &params.Action, Actor: params.Actor})
			if err != nil {
				return orchd.PaneOutcome{}, err
			}
			return *driven.Outcome, nil
		},
	})
}
