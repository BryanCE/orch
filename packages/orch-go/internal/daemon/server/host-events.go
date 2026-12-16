package server

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// endsAgent reports whether an event says the agent is gone on its host: closed there, or its process exited.
func endsAgent(event orchd.NotifyEvent) (bool, error) {
	kind, err := event.Kind()
	if err != nil {
		return false, err
	}
	if kind == orchd.NotifyEventKindClosed {
		return true, nil
	}
	if kind != orchd.NotifyEventKindTransition {
		return false, nil
	}
	transition, err := event.AsTransition()
	if err != nil {
		return false, err
	}
	return transition.NewState == orchd.TransitionStateExited, nil
}

// activityPatch is a transition's run activity as the status this host keeps for the agent: what
// this host reads while it cannot ask the agent's host.
func activityPatch(event orchd.NotifyEvent) (types.PlaceFreeStatusPatch, error) {
	kind, err := event.Kind()
	if err != nil {
		return types.PlaceFreeStatusPatch{}, err
	}
	switch kind {
	case orchd.NotifyEventKindTransition:
		value, err := event.AsTransition()
		if err != nil {
			return types.PlaceFreeStatusPatch{}, err
		}
		return reportedRun{state: orchd.AgentState(value.NewState), dispatchID: value.DispatchId, task: value.Task, lastText: value.LastText, lastError: value.LastError, cost: value.Cost, tokens: value.Tokens}.patch(), nil
	case orchd.NotifyEventKindAsking:
		value, err := event.AsAsking()
		if err != nil {
			return types.PlaceFreeStatusPatch{}, err
		}
		return reportedRun{state: orchd.AgentState(value.NewState), dispatchID: value.DispatchId, task: value.Task, lastText: value.LastText, lastError: value.LastError, cost: value.Cost, tokens: value.Tokens}.patch(), nil
	case orchd.NotifyEventKindMessage, orchd.NotifyEventKindClosed, orchd.NotifyEventKindHarness, orchd.NotifyEventKindTask:
	}
	return types.PlaceFreeStatusPatch{}, fmt.Errorf("event type %q has no activity", kind)
}

// reportedRun is what a transition or an asking event says of the agent's run; an empty text says nothing.
type reportedRun struct {
	state                                 orchd.AgentState
	dispatchID, task, lastText, lastError string
	cost                                  orchd.Optional[float64]
	tokens                                *orchd.TokenTotals
}

// patch is the status change the report makes: each thing the event does not say is kept.
func (run reportedRun) patch() types.PlaceFreeStatusPatch {
	var tokens *orchd.ReportedTokens
	if run.tokens != nil {
		tokens = &orchd.ReportedTokens{
			Input: floatOrZero(run.tokens.Input.Pointer()), Output: floatOrZero(run.tokens.Output.Pointer()),
			CacheRead: floatOrZero(run.tokens.CacheRead.Pointer()), CacheWrite: floatOrZero(run.tokens.CacheWrite.Pointer()),
		}
	}
	return types.PlaceFreeStatusPatch{
		State: run.state, DispatchId: orchd.NonEmpty(run.dispatchID).PatchOrKeep(), Task: orchd.NonEmpty(run.task).PatchOrKeep(),
		Cost: run.cost.PatchOrKeep(), LastText: orchd.NonEmpty(run.lastText).PatchOrKeep(),
		LastError: orchd.NonEmpty(run.lastError).PatchOrKeep(), Tokens: orchd.PatchSetOrKeep(tokens),
	}
}

func floatOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

// stringPointer returns a pointer to a copy of value.
func stringPointer(value string) *string { return &value }

// ApplyHostEvent applies an event a linked host's orchd sent about an agent this host asked it to run.
func ApplyHostEvent(ctx context.Context, state *DaemonState, host types.LinkedHost, event orchd.NotifyEvent, now time.Time) error {
	db := state.Store.Get()
	location, err := db.AgentLocation(ctx, eventKey(event))
	if err != nil {
		return err
	}
	if location != nil && string(location.Host) == string(host.ID) {
		at := now.UnixMilli()
		kind, err := event.Kind()
		if err != nil {
			return err
		}
		if kind == orchd.NotifyEventKindTransition || kind == orchd.NotifyEventKindAsking {
			patch, err := activityPatch(event)
			if err != nil {
				return err
			}
			if _, err := WriteAgentState(state, ctx, db, eventKey(event), patch, at); err != nil {
				return err
			}
		}
		ends, err := endsAgent(event)
		if err != nil {
			return err
		}
		if ends {
			view, err := db.AgentView(ctx, eventKey(event))
			if err != nil {
				return err
			}
			if view != nil && !view.EndedAt.Set {
				if err := db.EndAgent(ctx, eventKey(event), at, ""); err != nil {
					return err
				}
			}
			agent, err := eventAgent(event)
			if err != nil {
				return err
			}
			name := eventKey(event)
			if agent != nil {
				name = *agent
			}
			newState, err := eventNewState(event)
			if err != nil {
				return err
			}
			state.Hosts.EndScreen(eventKey(event), fmt.Sprintf("%s %s on %s", name, newState, host.Name))
		}
	}
	relayed, err := RelayedEvent(ctx, db, event)
	if err != nil {
		return err
	}
	PublishRelayed(state, relayed)
	return nil
}

// RelayedEvent returns a linked host's event as this host publishes it: what that host said, with the agent's
// spawner and holder as this host's store has them.
func RelayedEvent(ctx context.Context, db *store.Store, event orchd.NotifyEvent) (orchd.NotifyEvent, error) {
	view, err := db.AgentView(ctx, eventKey(event))
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	var spawnedBy, spawnedByLabel, holder string
	if view != nil {
		if view.SpawnedBy.Set {
			spawnedBy = view.SpawnedBy.Value
		}
		if view.SpawnedByName.Set {
			spawnedByLabel = view.SpawnedByName.Value
		}
		if view.HeldBy != nil {
			holder = view.HeldBy.OrchId
		}
	}
	kind, err := event.Kind()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	var relayed orchd.NotifyEvent
	switch kind {
	case orchd.NotifyEventKindTransition:
		value, err := event.AsTransition()
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		value.SpawnedBy, value.SpawnedByLabel, value.Holder = spawnedBy, spawnedByLabel, holder
		if err := relayed.FromNotifyEventTransition(value); err != nil {
			return orchd.NotifyEvent{}, err
		}
	case orchd.NotifyEventKindAsking:
		value, err := event.AsAsking()
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		value.SpawnedBy, value.SpawnedByLabel, value.Holder = spawnedBy, spawnedByLabel, holder
		if err := relayed.FromNotifyEventAsking(value); err != nil {
			return orchd.NotifyEvent{}, err
		}
	case orchd.NotifyEventKindMessage:
		value, err := event.AsMessage()
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		value.SpawnedBy, value.SpawnedByLabel, value.Holder = spawnedBy, spawnedByLabel, holder
		if err := relayed.FromNotifyEventMessage(value); err != nil {
			return orchd.NotifyEvent{}, err
		}
	case orchd.NotifyEventKindClosed:
		value, err := event.AsClosed()
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		value.SpawnedBy, value.SpawnedByLabel, value.Holder = spawnedBy, spawnedByLabel, holder
		if err := relayed.FromNotifyEventClosed(value); err != nil {
			return orchd.NotifyEvent{}, err
		}
	case orchd.NotifyEventKindHarness:
		value, err := event.AsHarness()
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		value.SpawnedBy, value.SpawnedByLabel, value.Holder = spawnedBy, spawnedByLabel, holder
		if err := relayed.FromNotifyEventHarness(value); err != nil {
			return orchd.NotifyEvent{}, err
		}
	case orchd.NotifyEventKindTask:
		value, err := event.AsTask()
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		value.SpawnedBy, value.SpawnedByLabel, value.Holder = spawnedBy, spawnedByLabel, holder
		if err := relayed.FromNotifyEventTask(value); err != nil {
			return orchd.NotifyEvent{}, err
		}
	default:
		return orchd.NotifyEvent{}, fmt.Errorf("event kind %s is not relayed", kind)
	}
	return relayed, nil
}

// ReconcileHostAgents brings this host's references level with what a linked host's orchd holds now of the agents
// this host asked it to run, as its link comes up. Events move a reference only while that host still keeps them:
// one it pruned, or one published by a store it has since replaced, never arrives. Its rows are the state itself,
// so each reference that differs takes the transition that host would have sent, and a monitor here sees it. An
// agent that host holds as ended, or no longer holds, ends here. askedAt is when the rows were asked for: a
// reference made since is not in them, and is left alone.
func ReconcileHostAgents(ctx context.Context, state *DaemonState, host types.LinkedHost, rows []orchd.StatusRow, askedAt int64, now time.Time) error {
	db := state.Store.Get()
	there := make(map[string]orchd.StatusRow, len(rows))
	for _, row := range rows {
		there[row.Key] = row
	}
	views, err := db.AgentViews(ctx)
	if err != nil {
		return err
	}
	for _, view := range views {
		if view.EndedAt.Set || string(view.Environment.Host.Id) != string(host.ID) || view.CreatedAt >= float64(askedAt) {
			continue
		}
		row, exists := there[view.Id]
		var rowPtr *orchd.StatusRow
		if exists {
			rowPtr = &row
		}
		entry, err := state.Presence.PresenceEntry(ctx, view.Id)
		if err != nil {
			return err
		}
		oldState := orchd.AgentStateUnknown
		if entry != nil && entry.Status != nil {
			oldState = agentstate.ParseAgentState(entry.Status.State)
		}
		newState, present := stateThere(rowPtr)
		if !present || newState == oldState {
			continue
		}
		logHostAgentReconciled(state.Services.Logger, host.Name, view.Id, oldState, newState)
		event, err := eventFromRow(view, host, rowPtr, oldState, newState, now)
		if err != nil {
			return err
		}
		if err := ApplyHostEvent(ctx, state, host, event, now); err != nil {
			return err
		}
	}
	return nil
}

// stateThere is the state a linked host's row gives an agent: exited once that host holds it as ended or holds no
// row for it at all, else what the row reports. A nil result says the row reports no known state.
func stateThere(row *orchd.StatusRow) (orchd.AgentState, bool) {
	if row == nil || row.Exited || !row.Alive {
		return orchd.AgentStateExited, true
	}
	state := orchd.AgentState(row.State)
	if !state.Valid() {
		return "", false
	}
	return state, true
}

// eventFromRow returns the event a linked host would have published when an agent reached the state its row shows
// now, carrying what a monitor here prints for it: its task, its last text, its cost.
func eventFromRow(view orchd.AgentView, host types.LinkedHost, row *orchd.StatusRow, oldState, newState orchd.AgentState, now time.Time) (orchd.NotifyEvent, error) {
	var model, dispatchID, task, lastText string
	var cost *float64
	lastError := fmt.Sprintf("%s no longer holds this agent", host.Name)
	if row != nil {
		model, cost = row.Model, &row.Cost
		dispatchID, task, lastText = row.DispatchId.Value, row.Task.Value, row.LastText.Value
		lastError = row.EndReason.Value
	}
	space := view.Environment.Space.Value
	base := orchd.NotifyEventTransition{
		Agent: orchd.Some(view.Name), Cost: orchd.OfPointer(cost), DispatchId: dispatchID,
		Host: view.Environment.Host, Key: view.Id, LastError: lastError, LastText: lastText,
		Model: orchd.NonEmpty(model), Name: orchd.PatchSet(view.Name), OldState: oldState, Space: space,
		Task: task, Ts: now.UTC().Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z"),
		Type: orchd.Transition,
	}
	if view.SpawnedBy.Set {
		base.SpawnedBy = view.SpawnedBy.Value
	}
	if view.SpawnedByName.Set {
		base.SpawnedByLabel = view.SpawnedByName.Value
	}
	if view.HeldBy != nil {
		base.Holder = view.HeldBy.OrchId
	}
	if newState == orchd.AgentStateAsking {
		asking := orchd.NotifyEventAsking{
			Agent: base.Agent, Cost: base.Cost, DispatchId: base.DispatchId, LastError: base.LastError,
			LastText: base.LastText, Model: base.Model, Name: base.Name, NewState: orchd.NotifyEventAskingNewStateAsking,
			OldState: oldState, Space: base.Space, Tab: base.Tab, Task: base.Task, Ts: base.Ts,
			Host: base.Host, Key: base.Key, SpawnedBy: base.SpawnedBy, SpawnedByLabel: base.SpawnedByLabel,
			Holder: base.Holder, AskCount: 1, GaveUp: false, Type: orchd.NotifyEventAskingTypeAsking,
		}
		event, err := orchd.NewNotifyEventAsking(asking)
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		return event, nil
	}
	base.NewState = orchd.TransitionState(newState)
	event, err := orchd.NewNotifyEventTransition(base)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	return event, nil
}

func eventKey(event orchd.NotifyEvent) string {
	kind, err := event.Kind()
	if err != nil {
		return ""
	}
	switch kind {
	case orchd.NotifyEventKindTransition:
		value, err := event.AsTransition()
		if err == nil {
			return value.Key
		}
	case orchd.NotifyEventKindAsking:
		value, err := event.AsAsking()
		if err == nil {
			return value.Key
		}
	case orchd.NotifyEventKindMessage:
		value, err := event.AsMessage()
		if err == nil {
			return value.Key
		}
	case orchd.NotifyEventKindClosed:
		value, err := event.AsClosed()
		if err == nil {
			return value.Key
		}
	case orchd.NotifyEventKindHarness:
		value, err := event.AsHarness()
		if err == nil {
			return value.Key
		}
	case orchd.NotifyEventKindTask:
		value, err := event.AsTask()
		if err == nil {
			return value.Key
		}
	}
	return ""
}

// eventAgent is the id of the agent the event is about, or nil when its session has none.
func eventAgent(event orchd.NotifyEvent) (*string, error) {
	kind, err := event.Kind()
	if err != nil {
		return nil, err
	}
	switch kind {
	case orchd.NotifyEventKindTransition:
		value, err := event.AsTransition()
		return value.Agent.Pointer(), err
	case orchd.NotifyEventKindAsking:
		value, err := event.AsAsking()
		return value.Agent.Pointer(), err
	case orchd.NotifyEventKindMessage:
		value, err := event.AsMessage()
		return value.Agent.Pointer(), err
	case orchd.NotifyEventKindClosed:
		value, err := event.AsClosed()
		return value.Agent.Pointer(), err
	case orchd.NotifyEventKindHarness:
		value, err := event.AsHarness()
		return value.Agent.Pointer(), err
	case orchd.NotifyEventKindTask:
		value, err := event.AsTask()
		return value.Agent.Pointer(), err
	default:
		return nil, fmt.Errorf("event kind %s names no agent", kind)
	}
}

// eventNewState is the state the event moves the agent into.
func eventNewState(event orchd.NotifyEvent) (string, error) {
	kind, err := event.Kind()
	if err != nil {
		return "", err
	}
	switch kind {
	case orchd.NotifyEventKindTransition:
		value, err := event.AsTransition()
		return string(value.NewState), err
	case orchd.NotifyEventKindAsking:
		value, err := event.AsAsking()
		return string(value.NewState), err
	case orchd.NotifyEventKindMessage:
		value, err := event.AsMessage()
		return string(value.NewState), err
	case orchd.NotifyEventKindClosed:
		value, err := event.AsClosed()
		return string(value.NewState), err
	case orchd.NotifyEventKindHarness:
		value, err := event.AsHarness()
		return string(value.NewState), err
	case orchd.NotifyEventKindTask:
		value, err := event.AsTask()
		return string(value.NewState), err
	default:
		return "", fmt.Errorf("event kind %s has no new state", kind)
	}
}

func logHostAgentReconciled(logger types.Logger, host, agent string, from, to orchd.AgentState) {
	if logger == nil {
		return
	}
	logger.Info("host.agent-reconciled", orchlog.Text("host", host), orchlog.Text("agent", agent), orchlog.Text("from", string(from)), orchlog.Text("to", string(to)))
}
