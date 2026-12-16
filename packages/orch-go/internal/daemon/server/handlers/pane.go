package handlers

import (
	"context"
	"fmt"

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

func paneInputRole(backend types.Backend[types.PlacedHandle]) (types.AgentInputRole[types.PlacedHandle], bool) {
	return presentRole(backend.Roles().AgentInput)
}

func paneZoomRole(backend types.Backend[types.PlacedHandle]) (types.ZoomRole[types.PlacedHandle], bool) {
	return presentRole(backend.Roles().Zooming)
}

func paneLabelRole(backend types.Backend[types.PlacedHandle]) (types.LabelRole[types.PlacedHandle], bool) {
	return presentRole(backend.Roles().Labeling)
}

func paneHomeRole(backend types.Backend[types.PlacedHandle]) (types.GroupHomeRole[types.PlacedHandle], bool) {
	return presentRole(backend.Roles().GroupHome)
}

func paneInventoryRole(backend types.Backend[types.PlacedHandle]) (types.PlacementInventoryRole[types.PlacedHandle], bool) {
	return presentRole(backend.Roles().PlacementInventory)
}

// groupOf is the group a pane is in, as its plexer lists it.
func groupOf(ctx context.Context, backend types.Backend[types.PlacedHandle], handle types.PlacedHandle) (orchd.Optional[string], error) {
	inventory := backend.Roles().PlacementInventory
	if inventory == nil {
		return orchd.Optional[string]{}, nil
	}
	items, err := (*inventory).List(ctx)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	for _, item := range items {
		if fmt.Sprint(item.Handle) == fmt.Sprint(handle) {
			return item.Group, nil
		}
	}
	return orchd.Optional[string]{}, nil
}

// paneNeed is what a verb needs of the agent's place: its input, which an environment holding the
// agent's terminal has with no pane, or a pane its plexer lists.
type paneNeed string

const (
	paneNeedInput paneNeed = "input"
	paneNeedPane  paneNeed = "pane"
)

// paneTarget is the role a pane verb drives, with the route it drives it through.
type paneTarget[Role any] struct {
	Role    Role
	handle  types.PlacedHandle
	backend types.Backend[types.PlacedHandle]
}

// answerOutcome is a pane verb that does not apply to the agent, with why.
func answerOutcome(reason, text string) (orchd.PaneOutcome, error) {
	var outcome orchd.PaneOutcome
	err := outcome.FromPaneAnswer(orchd.PaneOutcomeAnswer{Kind: "answer", Reason: orchd.PaneAnswerReason(reason), Text: text})
	return outcome, err
}

// doneOutcome is a pane verb done: the pane's handle, and the group it is in after the verb.
func doneOutcome(handle string, group orchd.Optional[string]) (orchd.PaneOutcome, error) {
	return orchd.NewPaneOutcomeDone(orchd.PaneOutcomeDone{Kind: "done", Handle: handle, Group: group})
}

// onPane does `act` with the role a pane verb drives, or answers why the verb does not apply. An
// environment that lists no panes has none to show, focus, zoom or move.
func onPane[T any](ctx context.Context, state *server.DaemonState, agent types.HereAgent, command string, need paneNeed, roleOf func(backend types.Backend[types.PlacedHandle]) (T, bool), act func(role T, handle types.PlacedHandle, backend types.Backend[types.PlacedHandle]) (orchd.Optional[string], error)) (orchd.PaneOutcome, error) {
	db := dbOf(state)
	route, err := dispatch.ResolveTargetRoute(ctx, state.Backends, db, agent)
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	var role T
	hasRole := false
	if route != nil {
		role, hasRole = roleOf(route.Backend)
	}
	var pane *paneTarget[T]
	if route != nil && hasRole {
		pane = &paneTarget[T]{Role: role, handle: route.Handle, backend: route.Backend}
	}
	placed := route != nil && (need == paneNeedInput || route.Backend.Roles().PlacementInventory != nil)
	view, err := db.AgentView(ctx, agent.ID)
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
	target := plan.Role
	if target == nil {
		return orchd.PaneOutcome{}, fmt.Errorf("pane boundary gave no role for %s", command)
	}
	group, err := act(target.Role, target.handle, target.backend)
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	return doneOutcome(shared.DescribeHandle(fmt.Sprint(target.handle)), group)
}

// destinationGroup is the group a move lands in: one named by id or label, else the group of the
// agent so named, when that agent runs here: a pane on another host is in no group on this
// machine.
func destinationGroup(ctx context.Context, state *server.DaemonState, backend types.Backend[types.PlacedHandle], home types.GroupHomeRole[types.PlacedHandle], tab string) (string, error) {
	db := dbOf(state)
	listed, err := home.List(ctx)
	if err != nil {
		return "", err
	}
	candidates := groups.GroupsNamed(listed, tab)
	if len(candidates) > 1 {
		return "", refusals.AmbiguousTargetRefusal(tab, groups.AmbiguousGroups(candidates))
	}
	if len(candidates) == 1 {
		return candidates[0].Id, nil
	}
	key, err := links.NormalizeControlTarget(ctx, db, state.Presence, tab)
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
	var group orchd.Optional[string]
	if namedAgent := processplace.HereOrNull(place); namedAgent != nil {
		pane, err := db.PaneOf(ctx, *namedAgent)
		if err != nil {
			return "", err
		}
		if pane.Handle.Set {
			group, err = groupOf(ctx, backend, types.PlacedHandle(pane.Handle.Value))
			if err != nil {
				return "", err
			}
		}
	}
	if !group.Set {
		return "", fmt.Errorf(`No group found for target "%s".`, tab)
	}
	return group.Value, nil
}

// placementBesides is where a pane should land in a group, ignoring the pane itself: a pane already
// in that group is never planned as its own split target.
func placementBesides(ctx context.Context, state *server.DaemonState, backend types.Backend[types.PlacedHandle], group string, mover types.PlacedHandle) (types.TilePlacement, error) {
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return types.TilePlacement{}, err
	}
	firstSplit := string(settings.Tiling.FirstSplit)
	role := backend.Roles().GroupLayout
	if role == nil {
		return backends.TilePlacementFor(types.BackendGroupLayout[types.PlacedHandle]{Group: group}, types.TileFirstSplit(firstSplit), ""), nil
	}
	layout, err := (*role).Read(ctx, group)
	if err != nil {
		return types.TilePlacement{}, err
	}
	return backends.TilePlacementFor(layout, types.TileFirstSplit(firstSplit), fmt.Sprint(mover)), nil
}

// movePane moves a pane to a group, or to a new one. The pane moved; the agent did not become
// another agent, so its handle interval closes and a new one opens.
func movePane(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneActionMove, home types.GroupHomeRole[types.PlacedHandle], handle types.PlacedHandle, backend types.Backend[types.PlacedHandle]) (orchd.Optional[string], error) {
	var group orchd.Optional[string]
	if action.Tab.Set {
		destination, err := destinationGroup(ctx, state, backend, home, action.Tab.Value)
		if err != nil {
			return orchd.Optional[string]{}, err
		}
		group = orchd.Some(destination)
	}
	// Default: land on the destination group's biggest pane so it stays balanced; an explicit split wins.
	split := orchd.PaneActionMoveSplitRight
	if action.Split.Set {
		split = action.Split.Value
	}
	var against *types.PlacedHandle
	if !action.Split.Set && group.Set {
		placement, err := placementBesides(ctx, state, backend, group.Value, handle)
		if err != nil {
			return orchd.Optional[string]{}, err
		}
		split = placement.Split
		if placement.TargetHandle != nil {
			switch target := (*placement.TargetHandle).(type) {
			case types.PlacedHandle:
				against = &target
			case types.HeadlessHandle:
			}
		}
	}
	if err := home.Move(ctx, types.MoveRequest[types.PlacedHandle]{Handle: handle, Group: group, Split: split, Against: against, Label: action.Label}); err != nil {
		return orchd.Optional[string]{}, err
	}
	if err := dbOf(state).SetHandle(ctx, agent, state.Clock().UnixMilli(), fmt.Sprint(handle)); err != nil {
		return orchd.Optional[string]{}, err
	}
	return group, nil
}

func onPaneInput(ctx context.Context, state *server.DaemonState, agent types.HereAgent, command string, need paneNeed, action func(types.AgentInputRole[types.PlacedHandle], types.PlacedHandle) error) (orchd.PaneOutcome, error) {
	return onPane(ctx, state, agent, command, need, paneInputRole, func(input types.AgentInputRole[types.PlacedHandle], handle types.PlacedHandle, _ types.Backend[types.PlacedHandle]) (orchd.Optional[string], error) {
		return orchd.Optional[string]{}, action(input, handle)
	})
}

// PaneHere works the pane of an agent this orchd runs.
func PaneHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction) (orchd.PaneOutcome, error) {
	kind, err := action.Kind()
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	switch kind {
	case orchd.PaneActionKindKeys:
		return paneKeys(ctx, state, agent, action)
	case orchd.PaneActionKindFocus:
		return onPaneInput(ctx, state, agent, "focus", paneNeedPane, func(input types.AgentInputRole[types.PlacedHandle], handle types.PlacedHandle) error {
			return input.Focus(ctx, handle)
		})
	case orchd.PaneActionKindZoom:
		return paneZoom(ctx, state, agent, action)
	case orchd.PaneActionKindLabel:
		return paneLabel(ctx, state, agent, action)
	case orchd.PaneActionKindMove:
		return paneMove(ctx, state, agent, action)
	case orchd.PaneActionKindGroup:
		return onPane(ctx, state, agent, "tab", paneNeedPane, paneInventoryRole, func(_ types.PlacementInventoryRole[types.PlacedHandle], handle types.PlacedHandle, backend types.Backend[types.PlacedHandle]) (orchd.Optional[string], error) {
			return groupOf(ctx, backend, handle)
		})
	default:
		return orchd.PaneOutcome{}, fmt.Errorf("unknown pane action %s", kind)
	}
}

func paneKeys(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction) (orchd.PaneOutcome, error) {
	keys, err := action.AsKeys()
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	return onPaneInput(ctx, state, agent, "keys", paneNeedInput, func(input types.AgentInputRole[types.PlacedHandle], handle types.PlacedHandle) error {
		return input.SendKeys(ctx, handle, keys.Keys)
	})
}

func paneZoom(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction) (orchd.PaneOutcome, error) {
	zoom, err := action.AsZoom()
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	return onPane(ctx, state, agent, "zoom", paneNeedPane, paneZoomRole, func(role types.ZoomRole[types.PlacedHandle], handle types.PlacedHandle, _ types.Backend[types.PlacedHandle]) (orchd.Optional[string], error) {
		return orchd.Optional[string]{}, role.SetZoom(ctx, handle, zoom.Mode)
	})
}

func paneLabel(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction) (orchd.PaneOutcome, error) {
	label, err := action.AsLabel()
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	return onPane(ctx, state, agent, "rename --pane", paneNeedPane, paneLabelRole, func(labeling types.LabelRole[types.PlacedHandle], handle types.PlacedHandle, _ types.Backend[types.PlacedHandle]) (orchd.Optional[string], error) {
		return orchd.Optional[string]{}, labeling.SetLabel(ctx, handle, label.Label)
	})
}

func paneMove(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action orchd.PaneAction) (orchd.PaneOutcome, error) {
	move, err := action.AsMove()
	if err != nil {
		return orchd.PaneOutcome{}, err
	}
	return onPane(ctx, state, agent, "move", paneNeedPane, paneHomeRole, func(home types.GroupHomeRole[types.PlacedHandle], handle types.PlacedHandle, backend types.Backend[types.PlacedHandle]) (orchd.Optional[string], error) {
		return movePane(ctx, state, agent, move, home, handle, backend)
	})
}

// PaneAnywhere answers `agent-pane`: work an agent's pane where it runs. A group read names a
// group on the agent's own host, so it is refused for an agent on another one: this machine's tabs
// do not hold it.
func PaneAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentPaneParams) (wire.AgentPaneResult, error) {
	key := params.Target
	return atAgentHost(ctx, state, key, agentHostActs[orchd.PaneOutcome]{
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
			request, err := orchd.NewPeerDrivePane(orchd.PeerDrivePane{Action: orchd.PeerDrivePaneActionPane, Key: key, Pane: params.Action, Actor: orchd.NonEmpty(params.Actor)})
			if err != nil {
				return orchd.PaneOutcome{}, err
			}
			driven, err := driveOnHost(ctx, state, hostLink, request)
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
