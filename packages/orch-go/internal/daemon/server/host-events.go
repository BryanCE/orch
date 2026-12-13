package server

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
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
	var state orchd.AgentState
	var dispatchID, task, lastText, lastError *string
	var cost *float64
	var tokens *orchd.ReportedTokens
	switch kind {
	case orchd.NotifyEventKindTransition:
		value, err := event.AsTransition()
		if err != nil {
			return types.PlaceFreeStatusPatch{}, err
		}
		state = orchd.AgentState(value.NewState)
		dispatchID, task, cost = value.DispatchId, value.Task, value.Cost
		lastText, lastError = value.LastText, value.LastError
		if value.Tokens != nil {
			tokens = &orchd.ReportedTokens{
				Input: floatOrZero(value.Tokens.Input), Output: floatOrZero(value.Tokens.Output),
				CacheRead: floatOrZero(value.Tokens.CacheRead), CacheWrite: floatOrZero(value.Tokens.CacheWrite),
			}
		}
	case orchd.NotifyEventKindAsking:
		value, err := event.AsAsking()
		if err != nil {
			return types.PlaceFreeStatusPatch{}, err
		}
		state = orchd.AgentState(value.NewState)
		dispatchID, task, cost = value.DispatchId, value.Task, value.Cost
		lastText, lastError = value.LastText, value.LastError
		if value.Tokens != nil {
			tokens = &orchd.ReportedTokens{
				Input: floatOrZero(value.Tokens.Input), Output: floatOrZero(value.Tokens.Output),
				CacheRead: floatOrZero(value.Tokens.CacheRead), CacheWrite: floatOrZero(value.Tokens.CacheWrite),
			}
		}
	default:
		return types.PlaceFreeStatusPatch{}, fmt.Errorf("event type %q has no activity", kind)
	}
	return types.PlaceFreeStatusPatch{State: &state, DispatchId: dispatchID, Task: task, Cost: cost, LastText: lastText, LastError: lastError, Tokens: tokens}, nil
}

func floatOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func hostEventStringPointer(value string) *string { return &value }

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
			if _, err := presence.RecordAgentState(ctx, db, eventKey(event), patch, at); err != nil {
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
			if view != nil && view.EndedAt == nil {
				if err := db.EndAgent(ctx, eventKey(event), at, nil); err != nil {
					return err
				}
			}
			name := eventKey(event)
			if agent := eventAgent(event); agent != nil {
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
	var fields map[string]json.RawMessage
	data, err := json.Marshal(event)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return orchd.NotifyEvent{}, err
	}
	delete(fields, "spawnedBy")
	delete(fields, "holder")
	delete(fields, "spawnedByLabel")
	if view != nil {
		if view.SpawnedBy != nil {
			fields["spawnedBy"], _ = json.Marshal(*view.SpawnedBy)
		}
		if view.SpawnedByName != nil {
			fields["spawnedByLabel"], _ = json.Marshal(*view.SpawnedByName)
		}
		if view.HeldBy != nil {
			fields["holder"], _ = json.Marshal(view.HeldBy.OrchId)
		}
	}
	data, err = json.Marshal(fields)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	var relayed orchd.NotifyEvent
	if err := json.Unmarshal(data, &relayed); err != nil {
		return orchd.NotifyEvent{}, err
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
		if view.EndedAt != nil || string(view.Environment.Host.Id) != string(host.ID) || view.CreatedAt >= float64(askedAt) {
			continue
		}
		row, exists := there[view.Id]
		var rowPtr *orchd.StatusRow
		if exists {
			rowPtr = &row
		}
		entry, err := presence.PresenceEntry(ctx, db, view.Id)
		if err != nil {
			return err
		}
		var known any
		if entry != nil && entry.Status != nil {
			known = entry.Status.State
		}
		oldState := agentstate.AgentStateFrom(known)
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
	var model, dispatchID, task, lastText, lastError *string
	var cost *float64
	if row != nil {
		model, dispatchID, task, lastText = stringPointer(row.Model), row.DispatchId, row.Task, row.LastText
		cost = &row.Cost
		if row.EndReason != nil {
			lastError = row.EndReason
		}
	} else {
		lastError = hostEventStringPointer(fmt.Sprintf("%s no longer holds this agent", host.Name))
	}
	base := orchd.NotifyEvent0{
		Agent: hostEventStringPointer(view.Name), Cost: cost, DispatchId: dispatchID,
		Host: view.Environment.Host, Key: view.Id, LastError: lastError, LastText: lastText,
		Model: model, Name: hostEventStringPointer(view.Name), OldState: oldState, Space: view.Environment.Space,
		Tab: nil, Task: task, Ts: now.UTC().Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z"),
		Type: orchd.Transition,
	}
	if view.SpawnedBy != nil {
		base.SpawnedBy = view.SpawnedBy
	}
	if view.SpawnedByName != nil {
		base.SpawnedByLabel = view.SpawnedByName
	}
	if view.HeldBy != nil {
		base.Holder = hostEventStringPointer(view.HeldBy.OrchId)
	}
	var event orchd.NotifyEvent
	if newState == orchd.AgentStateAsking {
		asking := orchd.NotifyEvent1{
			Agent: base.Agent, Cost: base.Cost, DispatchId: base.DispatchId, LastError: base.LastError,
			LastText: base.LastText, Model: base.Model, Name: base.Name, NewState: orchd.NotifyEvent1NewStateAsking,
			OldState: oldState, Space: base.Space, Tab: base.Tab, Task: base.Task, Ts: base.Ts,
			Host: base.Host, Key: base.Key, SpawnedBy: base.SpawnedBy, SpawnedByLabel: base.SpawnedByLabel,
			Holder: base.Holder, AskCount: 1, GaveUp: false, Type: orchd.NotifyEvent1TypeAsking,
		}
		if err := event.FromNotifyEvent1(asking); err != nil {
			return orchd.NotifyEvent{}, err
		}
		return event, nil
	}
	base.NewState = orchd.TransitionState(newState)
	if err := event.FromNotifyEvent0(base); err != nil {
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

func eventAgent(event orchd.NotifyEvent) *string {
	var fields map[string]json.RawMessage
	data, err := json.Marshal(event)
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(data, &fields); err != nil || len(fields["agent"]) == 0 || string(fields["agent"]) == "null" {
		return nil
	}
	var agent string
	if json.Unmarshal(fields["agent"], &agent) != nil {
		return nil
	}
	return &agent
}

func eventNewState(event orchd.NotifyEvent) (string, error) {
	var fields map[string]json.RawMessage
	data, err := json.Marshal(event)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return "", err
	}
	var state string
	if err := json.Unmarshal(fields["newState"], &state); err != nil {
		return "", err
	}
	return state, nil
}

func logHostAgentReconciled(logger types.Logger, host, agent string, from, to orchd.AgentState) {
	if logger == nil {
		return
	}
	fields := map[string]types.LogValue{
		"host": marshalLogValue(host), "agent": marshalLogValue(agent),
		"from": marshalLogValue(string(from)), "to": marshalLogValue(string(to)),
	}
	logger.Info("host.agent-reconciled", fields, nil)
}

func marshalLogValue(value string) types.LogValue {
	data, _ := json.Marshal(value)
	return types.LogValue(data)
}
