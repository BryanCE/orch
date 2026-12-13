package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/groups"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	refusals "github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// presentRole is the role a backend holds, or false when the environment holds none.
func presentRole[R any](role *R) (R, bool) {
	if role == nil {
		var none R
		return none, false
	}
	return *role, true
}

func paneInputRole(backend types.Backend[types.BackendHandle]) (types.AgentInputRole[types.BackendHandle], bool) {
	return presentRole(backend.AgentInput())
}

func paneZoomRole(backend types.Backend[types.BackendHandle]) (types.ZoomRole[types.BackendHandle], bool) {
	return presentRole(backend.Zooming())
}

func paneLabelRole(backend types.Backend[types.BackendHandle]) (types.LabelRole[types.BackendHandle], bool) {
	return presentRole(backend.Labeling())
}

func paneHomeRole(backend types.Backend[types.BackendHandle]) (types.GroupHomeRole[types.BackendHandle], bool) {
	return presentRole(backend.GroupHome())
}

func paneInventoryRole(backend types.Backend[types.BackendHandle]) (types.PlacementInventoryRole[types.BackendHandle], bool) {
	return presentRole(backend.PlacementInventory())
}

// groupOf is the group a pane is in, as its plexer lists it.
func groupOf(ctx context.Context, backend types.Backend[types.BackendHandle], handle types.BackendHandle) (*string, error) {
	inventory := backend.PlacementInventory()
	if inventory == nil {
		return nil, nil
	}
	items, err := (*inventory).List(ctx)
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
	Backend types.Backend[types.BackendHandle]
}

// answerOutcome is a pane verb that does not apply to the agent, with why.
func answerOutcome(reason, text string) (orchd.PaneOutcome, error) {
	var outcome orchd.PaneOutcome
	err := outcome.FromPaneAnswer(orchd.PaneAnswer{Kind: "answer", Reason: orchd.PaneAnswerReason(reason), Text: text})
	return outcome, err
}

// doneOutcome is a pane verb done: the pane's handle, and the group it is in after the verb.
func doneOutcome(handle string, group *string) (orchd.PaneOutcome, error) {
	var outcome orchd.PaneOutcome
	err := outcome.FromPaneOutcome0(orchd.PaneOutcome0{Kind: "done", Handle: handle, Group: group})
	return outcome, err
}

// onPane does `act` with the role a pane verb drives, or answers why the verb does not apply. An
// environment that lists no panes has none to show, focus, zoom or move.
func onPane[T any](ctx context.Context, state *server.DaemonState, agent types.HereAgent, command string, need PaneNeed, roleOf func(backend types.Backend[types.BackendHandle]) (T, bool), act func(role T, handle types.BackendHandle, backend types.Backend[types.BackendHandle]) (*string, error)) (orchd.PaneOutcome, error) {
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
	placed := route != nil && (need == PaneNeedInput || route.Backend.PlacementInventory() != nil)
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
		return answerOutcome(plan.Reason, plan.Text)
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
	return doneOutcome(shared.DescribeHandle(fmt.Sprint(target.Handle)), group)
}

// destinationGroup is the group a move lands in: one named by id or label, else the group of the
// agent so named, when that agent runs here: a pane on another host is in no group on this
// machine.
func destinationGroup(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], home types.GroupHomeRole[types.BackendHandle], tab string) (string, error) {
	db := dbOf(state)
	listed, err := home.List(ctx)
	if err != nil {
		return "", err
	}
	candidates := groups.GroupsNamed(listed, tab)
	if len(candidates) > 1 {
		ambiguous := make([]types.AmbiguousCandidate, 0, len(candidates))
		for _, group := range candidates {
			name := group.Id
			if group.Label != nil {
				name = *group.Label
			}
			ambiguous = append(ambiguous, types.AmbiguousCandidate{Key: group.Id, Name: &name, Detail: nil})
		}
		return "", refusals.AmbiguousTargetRefusal(tab, ambiguous)
	}
	if len(candidates) == 1 {
		return candidates[0].Id, nil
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
			group, err = groupOf(ctx, backend, types.PlacedHandle(*pane.Handle))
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

// tilePlacementOf is a planned placement with its target handle, found by the name the planner gave it.
func tilePlacementOf(planned shared.TilePlacement, handles map[string]types.BackendHandle) types.TilePlacement {
	placement := types.TilePlacement{Split: types.BackendSplit(planned.Split)}
	if planned.TargetHandle != nil {
		if handle, ok := handles[*planned.TargetHandle]; ok {
			placement.TargetHandle = &handle
		}
	}
	return placement
}

// placementBesides is where a pane should land in a group, ignoring the pane itself: a pane already
// in that group is never planned as its own split target.
func placementBesides(ctx context.Context, state *server.DaemonState, backend types.Backend[types.BackendHandle], group string, mover types.BackendHandle) (types.TilePlacement, error) {
	settings, err := server.InstallSettings(ctx, state)
	if err != nil {
		return types.TilePlacement{}, err
	}
	firstSplit := string(settings.Tiling.FirstSplit)
	role := backend.GroupLayout()
	if role == nil {
		return tilePlacementOf(shared.OpeningPlacement(firstSplit), nil), nil
	}
	layout, err := backends.ReadGroupLayout(ctx, *role, group)
	if err != nil {
		return types.TilePlacement{}, err
	}
	kept := shared.BackendGroupLayout{Group: layout.Group, Placements: make([]shared.LayoutPlacement, 0, len(layout.Placements))}
	handles := make(map[string]types.BackendHandle, len(layout.Placements))
	for _, place := range layout.Placements {
		name := fmt.Sprint(place.Handle)
		if name == fmt.Sprint(mover) {
			continue
		}
		kept.Placements = append(kept.Placements, shared.LayoutPlacement{Handle: name, Rect: shared.BackendRect(place.Rect)})
		handles[name] = place.Handle
	}
	return tilePlacementOf(shared.PlanTilePlacement(kept, firstSplit), handles), nil
}

// movePane moves a pane to a group, or to a new one. The pane moved; the agent did not become
// another agent, so its handle interval closes and a new one opens.
func movePane(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction4, home types.GroupHomeRole[types.BackendHandle], handle types.BackendHandle, backend types.Backend[types.BackendHandle]) (*string, error) {
	var group *string
	if action.Tab != nil {
		destination, err := destinationGroup(ctx, state, backend, home, *action.Tab)
		if err != nil {
			return nil, err
		}
		group = &destination
	}
	// Default: land on the destination group's biggest pane so it stays balanced; an explicit split wins.
	split := types.BackendSplitRight
	if action.Split != nil {
		split = types.BackendSplit(*action.Split)
	}
	var against *types.BackendHandle
	if action.Split == nil && group != nil {
		placement, err := placementBesides(ctx, state, backend, *group, handle)
		if err != nil {
			return nil, err
		}
		split = placement.Split
		against = placement.TargetHandle
	}
	if err := home.Move(ctx, types.MoveRequest[types.BackendHandle]{Handle: handle, Group: group, Split: split, Against: against, Label: action.Label}); err != nil {
		return nil, err
	}
	if err := dbOf(state).SetHandle(ctx, agent, time.Now().UnixMilli(), fmt.Sprint(handle)); err != nil {
		return nil, err
	}
	return group, nil
}

// PaneHere works the pane of an agent this orchd runs.
func PaneHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction) (orchd.PaneOutcome, error) {
	kind, err := action.Kind()
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	switch kind {
	case orchd.PaneActionKindKeys:
		keys, err := action.AsKeys()
		if err != nil {
			return orchd.PaneOutcome{}, err
		}
		return onPane(ctx, state, agent, "keys", PaneNeedInput, paneInputRole, func(input types.AgentInputRole[types.BackendHandle], handle types.BackendHandle, _ types.Backend[types.BackendHandle]) (*string, error) {
			return nil, input.SendKeys(ctx, handle, keys.Keys)
		})
	case orchd.PaneActionKindFocus:
		return onPane(ctx, state, agent, "focus", PaneNeedPane, paneInputRole, func(input types.AgentInputRole[types.BackendHandle], handle types.BackendHandle, _ types.Backend[types.BackendHandle]) (*string, error) {
			return nil, input.Focus(ctx, handle)
		})
	case orchd.PaneActionKindZoom:
		zoom, err := action.AsZoom()
		if err != nil {
			return orchd.PaneOutcome{}, err
		}
		return onPane(ctx, state, agent, "zoom", PaneNeedPane, paneZoomRole, func(role types.ZoomRole[types.BackendHandle], handle types.BackendHandle, _ types.Backend[types.BackendHandle]) (*string, error) {
			return nil, role.SetZoom(ctx, handle, types.BackendZoomMode(zoom.Mode))
		})
	case orchd.PaneActionKindLabel:
		label, err := action.AsLabel()
		if err != nil {
			return orchd.PaneOutcome{}, err
		}
		return onPane(ctx, state, agent, "rename --pane", PaneNeedPane, paneLabelRole, func(labeling types.LabelRole[types.BackendHandle], handle types.BackendHandle, _ types.Backend[types.BackendHandle]) (*string, error) {
			return nil, labeling.SetLabel(ctx, handle, label.Label)
		})
	case orchd.PaneActionKindMove:
		move, err := action.AsMove()
		if err != nil {
			return orchd.PaneOutcome{}, err
		}
		return onPane(ctx, state, agent, "move", PaneNeedPane, paneHomeRole, func(home types.GroupHomeRole[types.BackendHandle], handle types.BackendHandle, backend types.Backend[types.BackendHandle]) (*string, error) {
			return movePane(ctx, state, agent, move, home, handle, backend)
		})
	case orchd.PaneActionKindGroup:
		return onPane(ctx, state, agent, "tab", PaneNeedPane, paneInventoryRole, func(_ types.PlacementInventoryRole[types.BackendHandle], handle types.BackendHandle, backend types.Backend[types.BackendHandle]) (*string, error) {
			return groupOf(ctx, backend, handle)
		})
	default:
		return orchd.PaneOutcome{}, fmt.Errorf("unknown pane action %s", kind)
	}
}

// PaneAnywhere answers `agent-pane`: work an agent's pane where it runs. A group read names a
// group on the agent's own host, so it is refused for an agent on another one: this machine's tabs
// do not hold it.
func PaneAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentPaneParams) (wire.AgentPaneResult, error) {
	key := params.Target
	return AtAgentHost(ctx, state, key, AgentHostActs[orchd.PaneOutcome]{
		Here: func(ctx context.Context, agent types.HereAgent) (orchd.PaneOutcome, error) {
			return PaneHere(ctx, state, agent, params.Action)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (orchd.PaneOutcome, error) {
			kind, err := params.Action.Kind()
			if err != nil {
				return orchd.PaneOutcome{}, err
			}
			if kind == orchd.PaneActionKindGroup {
				return orchd.PaneOutcome{}, fmt.Errorf("%s runs on host %s, so no tab on this machine holds it", key, host.Name)
			}
			var request orchd.PeerDrive
			if err := request.FromPeerDrive9(orchd.PeerDrive9{Action: orchd.PeerDrive9ActionPane, Key: key, Pane: params.Action, Actor: params.Actor}); err != nil {
				return orchd.PaneOutcome{}, err
			}
			driven, err := DriveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return orchd.PaneOutcome{}, err
			}
			answer, err := driven.AsPane()
			if err != nil {
				return orchd.PaneOutcome{}, err
			}
			return answer.Outcome, nil
		},
	})
}
