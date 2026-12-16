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
			Input: floatOrZero(run.tokens.Input), Output: floatOrZero(run.tokens.Output),
			CacheRead: floatOrZero(run.tokens.CacheRead), CacheWrite: floatOrZero(run.tokens.CacheWrite),
		}
	}
	return types.PlaceFreeStatusPatch{
		State: run.state, DispatchId: orchd.NonEmpty(run.dispatchID).PatchOrKeep(), Task: orchd.NonEmpty(run.task).PatchOrKeep(),
		Cost: run.cost.PatchOrKeep(), LastText: orchd.NonEmpty(run.lastText).PatchOrKeep(),
		LastError: orchd.NonEmpty(run.lastError).PatchOrKeep(), Tokens: orchd.PatchSetOrKeep(tokens),
	}
}

func floatOrZero(value orchd.Optional[float64]) float64 {
	if !value.Set {
		return 0
	}
	return value.Value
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
		if err := recordHostAgentEvent(ctx, state, db, host, event, now.UnixMilli()); err != nil {
			return err
		}
	}
	relayed, err := relayedEvent(ctx, db, event)
	if err != nil {
		return err
	}
	publishRelayed(state, relayed)
	return nil
}

// recordHostAgentEvent writes an event about an agent on a linked host into this host's record of that agent: its
// activity when the event carries one, and its end when the event says the agent is gone.
func recordHostAgentEvent(ctx context.Context, state *DaemonState, db *store.Store, host types.LinkedHost, event orchd.NotifyEvent, at int64) error {
	kind, err := event.Kind()
	if err != nil {
		return err
	}
	if kind == orchd.NotifyEventKindTransition || kind == orchd.NotifyEventKindAsking {
		if err := writeAgentActivity(ctx, state, db, event, at); err != nil {
			return err
		}
	}
	ends, err := endsAgent(event)
	if err != nil {
		return err
	}
	if ends {
		return endHostAgent(ctx, state, db, host, event, at)
	}
	return nil
}

// writeAgentActivity writes the run activity an event reports into the status this host keeps for the agent.
func writeAgentActivity(ctx context.Context, state *DaemonState, db *store.Store, event orchd.NotifyEvent, at int64) error {
	patch, err := activityPatch(event)
	if err != nil {
		return err
	}
	_, err = WriteAgentState(state, ctx, db, eventKey(event), patch, at)
	return err
}

// endHostAgent ends the agent in this host's store when it is still open, and puts its end on this host's screen.
func endHostAgent(ctx context.Context, state *DaemonState, db *store.Store, host types.LinkedHost, event orchd.NotifyEvent, at int64) error {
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
	if agent.Set {
		name = agent.Value
	}
	newState, err := eventNewState(event)
	if err != nil {
		return err
	}
	state.Hosts.EndScreen(eventKey(event), fmt.Sprintf("%s %s on %s", name, newState, host.Name))
	return nil
}

// relayedEvent returns a linked host's event as this host publishes it: what that host said, with the agent's
// spawner and holder as this host's store has them.
func relayedEvent(ctx context.Context, db *store.Store, event orchd.NotifyEvent) (orchd.NotifyEvent, error) {
	view, err := db.AgentView(ctx, eventKey(event))
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	var owners agentOwners
	if view != nil {
		if view.SpawnedBy.Set {
			owners.spawnedBy = view.SpawnedBy.Value
		}
		if view.SpawnedByName.Set {
			owners.spawnedByLabel = view.SpawnedByName.Value
		}
		if view.HeldBy != nil {
			owners.holder = view.HeldBy.OrchId
		}
	}
	kind, err := event.Kind()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	relay, ok := eventRelayer(kind)
	if !ok {
		return orchd.NotifyEvent{}, fmt.Errorf("event kind %s is not relayed", kind)
	}
	return relay(event, owners)
}

// agentOwners is the spawner and holder this host's store has for an agent: what a relayed event carries.
type agentOwners struct {
	spawnedBy, spawnedByLabel, holder string
}

// eventRelayer is the function that relays a kind of event with the agent's owners.
func eventRelayer(kind orchd.NotifyEventKind) (func(orchd.NotifyEvent, agentOwners) (orchd.NotifyEvent, error), bool) {
	switch kind {
	case orchd.NotifyEventKindTransition:
		return relayTransitionEvent, true
	case orchd.NotifyEventKindAsking:
		return relayAskingEvent, true
	case orchd.NotifyEventKindMessage:
		return relayMessageEvent, true
	case orchd.NotifyEventKindClosed:
		return relayClosedEvent, true
	case orchd.NotifyEventKindHarness:
		return relayHarnessEvent, true
	case orchd.NotifyEventKindTask:
		return relayTaskEvent, true
	}
	return nil, false
}

func relayTransitionEvent(event orchd.NotifyEvent, owners agentOwners) (orchd.NotifyEvent, error) {
	value, err := event.AsTransition()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	value.SpawnedBy, value.SpawnedByLabel, value.Holder = owners.spawnedBy, owners.spawnedByLabel, owners.holder
	var relayed orchd.NotifyEvent
	if err := relayed.FromNotifyEventTransition(value); err != nil {
		return orchd.NotifyEvent{}, err
	}
	return relayed, nil
}

func relayAskingEvent(event orchd.NotifyEvent, owners agentOwners) (orchd.NotifyEvent, error) {
	value, err := event.AsAsking()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	value.SpawnedBy, value.SpawnedByLabel, value.Holder = owners.spawnedBy, owners.spawnedByLabel, owners.holder
	var relayed orchd.NotifyEvent
	if err := relayed.FromNotifyEventAsking(value); err != nil {
		return orchd.NotifyEvent{}, err
	}
	return relayed, nil
}

func relayMessageEvent(event orchd.NotifyEvent, owners agentOwners) (orchd.NotifyEvent, error) {
	value, err := event.AsMessage()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	value.SpawnedBy, value.SpawnedByLabel, value.Holder = owners.spawnedBy, owners.spawnedByLabel, owners.holder
	var relayed orchd.NotifyEvent
	if err := relayed.FromNotifyEventMessage(value); err != nil {
		return orchd.NotifyEvent{}, err
	}
	return relayed, nil
}

func relayClosedEvent(event orchd.NotifyEvent, owners agentOwners) (orchd.NotifyEvent, error) {
	value, err := event.AsClosed()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	value.SpawnedBy, value.SpawnedByLabel, value.Holder = owners.spawnedBy, owners.spawnedByLabel, owners.holder
	var relayed orchd.NotifyEvent
	if err := relayed.FromNotifyEventClosed(value); err != nil {
		return orchd.NotifyEvent{}, err
	}
	return relayed, nil
}

func relayHarnessEvent(event orchd.NotifyEvent, owners agentOwners) (orchd.NotifyEvent, error) {
	value, err := event.AsHarness()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	value.SpawnedBy, value.SpawnedByLabel, value.Holder = owners.spawnedBy, owners.spawnedByLabel, owners.holder
	var relayed orchd.NotifyEvent
	if err := relayed.FromNotifyEventHarness(value); err != nil {
		return orchd.NotifyEvent{}, err
	}
	return relayed, nil
}

func relayTaskEvent(event orchd.NotifyEvent, owners agentOwners) (orchd.NotifyEvent, error) {
	value, err := event.AsTask()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	value.SpawnedBy, value.SpawnedByLabel, value.Holder = owners.spawnedBy, owners.spawnedByLabel, owners.holder
	var relayed orchd.NotifyEvent
	if err := relayed.FromNotifyEventTask(value); err != nil {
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
		if view.EndedAt.Set || string(view.Environment.Host.Id) != string(host.ID) || view.CreatedAt >= float64(askedAt) {
			continue
		}
		row, exists := there[view.Id]
		var rowPtr *orchd.StatusRow
		if exists {
			rowPtr = &row
		}
		if err := reconcileHostAgent(ctx, state, host, view, rowPtr, now); err != nil {
			return err
		}
	}
	return nil
}

// reconcileHostAgent moves this host's reference to one agent to the state the linked host's row for it shows, when
// that differs from the state this host has, and applies the transition that host would have sent.
func reconcileHostAgent(ctx context.Context, state *DaemonState, host types.LinkedHost, view orchd.AgentView, rowPtr *orchd.StatusRow, now time.Time) error {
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
		return nil
	}
	logHostAgentReconciled(state.Services.Logger, host.Name, view.Id, oldState, newState)
	event, err := eventFromRow(view, host, rowPtr, oldState, newState, now)
	if err != nil {
		return err
	}
	return ApplyHostEvent(ctx, state, host, event, now)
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
	var cost orchd.Optional[float64]
	lastError := fmt.Sprintf("%s no longer holds this agent", host.Name)
	if row != nil {
		model, cost = row.Model, orchd.Some(row.Cost)
		dispatchID, task, lastText = row.DispatchId.Value, row.Task.Value, row.LastText.Value
		lastError = row.EndReason.Value
	}
	space := view.Environment.Space.Value
	base := orchd.NotifyEventTransition{
		Agent: orchd.Some(view.Name), Cost: cost, DispatchId: dispatchID,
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

// eventKeyReader reads the agent key out of a kind of event.
func eventKeyReader(kind orchd.NotifyEventKind) (func(orchd.NotifyEvent) (string, error), bool) {
	switch kind {
	case orchd.NotifyEventKindTransition:
		return func(event orchd.NotifyEvent) (string, error) {
			value, err := event.AsTransition()
			return value.Key, err
		}, true
	case orchd.NotifyEventKindAsking:
		return func(event orchd.NotifyEvent) (string, error) {
			value, err := event.AsAsking()
			return value.Key, err
		}, true
	case orchd.NotifyEventKindMessage:
		return func(event orchd.NotifyEvent) (string, error) {
			value, err := event.AsMessage()
			return value.Key, err
		}, true
	case orchd.NotifyEventKindClosed:
		return func(event orchd.NotifyEvent) (string, error) {
			value, err := event.AsClosed()
			return value.Key, err
		}, true
	case orchd.NotifyEventKindHarness:
		return func(event orchd.NotifyEvent) (string, error) {
			value, err := event.AsHarness()
			return value.Key, err
		}, true
	case orchd.NotifyEventKindTask:
		return func(event orchd.NotifyEvent) (string, error) {
			value, err := event.AsTask()
			return value.Key, err
		}, true
	}
	return nil, false
}

func eventKey(event orchd.NotifyEvent) string {
	kind, err := event.Kind()
	if err != nil {
		return ""
	}
	read, ok := eventKeyReader(kind)
	if !ok {
		return ""
	}
	key, err := read(event)
	if err != nil {
		return ""
	}
	return key
}

// eventAgent is the id of the agent the event is about, or nil when its session has none.
func eventAgent(event orchd.NotifyEvent) (orchd.Optional[string], error) {
	kind, err := event.Kind()
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	switch kind {
	case orchd.NotifyEventKindTransition:
		value, err := event.AsTransition()
		return value.Agent, err
	case orchd.NotifyEventKindAsking:
		value, err := event.AsAsking()
		return value.Agent, err
	case orchd.NotifyEventKindMessage:
		value, err := event.AsMessage()
		return value.Agent, err
	case orchd.NotifyEventKindClosed:
		value, err := event.AsClosed()
		return value.Agent, err
	case orchd.NotifyEventKindHarness:
		value, err := event.AsHarness()
		return value.Agent, err
	case orchd.NotifyEventKindTask:
		value, err := event.AsTask()
		return value.Agent, err
	default:
		return orchd.Optional[string]{}, fmt.Errorf("event kind %s names no agent", kind)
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
