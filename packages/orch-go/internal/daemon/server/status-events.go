package server

import (
	"context"

	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// ReportedHarnessEvent is what a harness's extension says about one event of its session: the harness's own name for it, when it happened, and a summary.
type ReportedHarnessEvent struct {
	Event   string  `json:"event"`
	At      float64 `json:"at"`
	Summary string  `json:"summary"`
}

// eventHost returns the host the agent named by key runs on, or nil when no agent with that id is held in the store.
func eventHost(ctx context.Context, db *store.Store, key string) (*orchd.HostIdentity, error) {
	view, err := db.AgentView(ctx, types.AgentId(key))
	if err != nil || view == nil {
		return nil, err
	}
	host := view.Environment.Host
	return &host, nil
}

// HeldAgentHost returns the host of an agent the caller read from a row that references it.
func HeldAgentHost(ctx context.Context, db *store.Store, key string) (orchd.HostIdentity, error) {
	host, err := eventHost(ctx, db, key)
	if err != nil {
		return orchd.HostIdentity{}, err
	}
	if host == nil {
		return orchd.HostIdentity{}, fmt.Errorf("%s names no agent the store holds", key)
	}
	return *host, nil
}

func tokensOf(row orchd.AgentStatusRow) *orchd.TokenTotals {
	if !row.TokensIn.Set && !row.TokensOut.Set && !row.CacheRead.Set && !row.CacheWrite.Set {
		return nil
	}
	result := &orchd.TokenTotals{}
	if row.TokensIn.Set {
		result.Input = row.TokensIn
	}
	if row.TokensOut.Set {
		result.Output = row.TokensOut
	}
	if row.CacheRead.Set {
		result.CacheRead = row.CacheRead
	}
	if row.CacheWrite.Set {
		result.CacheWrite = row.CacheWrite
	}
	return result
}

func composeBase(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, state orchd.AgentState, now time.Time) (orchd.NotifyEventTransition, error) {
	id, err := resolveBaseIdentity(ctx, db, row.AgentId)
	if err != nil {
		return orchd.NotifyEventTransition{}, err
	}
	question, err := pendingOrBlockedQuestion(ctx, db, row, state)
	if err != nil {
		return orchd.NotifyEventTransition{}, err
	}
	lastError, lastText := collapsed(row.LastError), collapsed(row.LastText)
	event := orchd.NotifyEventTransition{Key: row.AgentId, Host: id.host, Agent: orchd.Some(id.agent), Name: id.name.PatchOrReset(), Model: modelSpecOf(row), Ts: now.UTC().Format("2006-01-02T15:04:05.000Z"), Cost: row.Cost, CtxPercent: row.ContextPercent, Tokens: tokensOf(row)}
	setEventIdentity(&event, id, row)
	setEventText(&event, composeTaskText(row, state, question), lastError, lastText, transitionReason(state, lastError, question), touchedFilesPtr(row))
	return event, nil
}

// agentBaseIdentity is who an agent is in a notify event: its host, space, holder, spawner and name.
type agentBaseIdentity struct {
	host           orchd.HostIdentity
	holder         orchd.Optional[string]
	space          orchd.Optional[string]
	spawnedBy      orchd.Optional[string]
	spawnedByLabel orchd.Optional[string]
	name           orchd.Optional[string]
	agent          string
}

// resolveBaseIdentity reads the agent's identity from its view, or from the held-agent host when the view is gone.
func resolveBaseIdentity(ctx context.Context, db *store.Store, key string) (agentBaseIdentity, error) {
	view, err := db.AgentView(ctx, types.AgentId(key))
	if err != nil {
		return agentBaseIdentity{}, err
	}
	if view == nil {
		host, err := HeldAgentHost(ctx, db, key)
		if err != nil {
			return agentBaseIdentity{}, err
		}
		return agentBaseIdentity{host: host, agent: notify.AbstractAgentLabel("space", key)}, nil
	}
	id := agentBaseIdentity{
		host:           view.Environment.Host,
		space:          view.Environment.Space,
		spawnedBy:      view.SpawnedBy,
		spawnedByLabel: view.SpawnedByName,
		name:           orchd.Some(view.Name),
		agent:          view.Name,
	}
	if view.HeldBy != nil {
		id.holder = orchd.Some(view.HeldBy.OrchId)
	}
	return id, nil
}

// pendingOrBlockedQuestion is the question an asking agent has pending, or else the row's blocked message.
func pendingOrBlockedQuestion(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, state orchd.AgentState) (orchd.Optional[string], error) {
	var question orchd.Optional[string]
	if state == orchd.AgentState("asking") {
		pending, err := db.PendingQuestion(ctx, types.AgentId(row.AgentId))
		if err != nil {
			return orchd.Optional[string]{}, err
		}
		if pending != nil {
			question = orchd.Some(pending.Question)
		}
	}
	if !question.Set {
		question = row.BlockedMessage
	}
	return question, nil
}

// composeTaskText is the short task line: the question for an asking agent, else the stripped task.
func composeTaskText(row orchd.AgentStatusRow, state orchd.AgentState, question orchd.Optional[string]) *string {
	if state == orchd.AgentState("asking") && question.Set && question.Value != "" {
		value := "Q: " + text.Truncate(util.Collapse(question.Value), 80)
		return &value
	}
	if row.Task.Set {
		value := text.Truncate(util.Collapse(workerprompt.StripWorkerHeader(row.Task.Value)), 80)
		if value != "" {
			return &value
		}
	}
	return nil
}

// transitionReason is the reason an agent in state stopped or is waiting: its last error, or its question.
func transitionReason(state orchd.AgentState, lastError *string, question orchd.Optional[string]) *string {
	switch state {
	case orchd.AgentStateError, orchd.AgentStateAborted:
		return lastError
	case orchd.AgentStateBlocked, orchd.AgentStateAsking:
		if question.Set && question.Value != "" {
			value := util.Collapse(question.Value)
			return &value
		}
	case orchd.AgentStateDone, orchd.AgentStateExited, orchd.AgentStateIdle, orchd.AgentStateUnknown, orchd.AgentStateWaiting, orchd.AgentStateWorking:
	}
	return nil
}

// modelSpecOf is the model spec of the row, or an unset Optional when the row has no model.
func modelSpecOf(row orchd.AgentStatusRow) orchd.Optional[string] {
	if row.ModelId.Set && row.ModelId.Value != "" {
		return orchd.Some(policy.ModelSpec(row.ModelId.Value, row.Thinking))
	}
	return orchd.Optional[string]{}
}

// touchedFilesPtr is the files the row touched, or nil when it touched none.
func touchedFilesPtr(row orchd.AgentStatusRow) *[]string {
	files := store.FilesTouchedOf(row)
	if len(files) == 0 {
		return nil
	}
	return &files
}

// setEventIdentity copies the identity fields and the dispatch id onto the event when they are set.
func setEventIdentity(event *orchd.NotifyEventTransition, id agentBaseIdentity, row orchd.AgentStatusRow) {
	if id.space.Set {
		event.Space = id.space.Value
	}
	if row.DispatchId.Set && row.DispatchId.Value != "" {
		event.DispatchId = row.DispatchId.Value
	}
	if id.spawnedBy.Set {
		event.SpawnedBy = id.spawnedBy.Value
	}
	if id.holder.Set {
		event.Holder = id.holder.Value
	}
	if id.spawnedByLabel.Set {
		event.SpawnedByLabel = id.spawnedByLabel.Value
	}
}

// setEventText copies the task, error, text, reason and touched files onto the event when they are set.
func setEventText(event *orchd.NotifyEventTransition, task, lastError, lastText, reason *string, touched *[]string) {
	if task != nil {
		event.Task = *task
	}
	if lastError != nil {
		event.LastError = *lastError
	}
	if lastText != nil {
		event.LastText = *lastText
	}
	if reason != nil {
		event.Reason = *reason
	}
	if touched != nil {
		event.FilesTouched = *touched
	}
}

func collapsed(value orchd.Optional[string]) *string {
	if !value.Set || value.Value == "" {
		return nil
	}
	result := util.Collapse(value.Value)
	return &result
}

// TransitionEventFromRow is the event for an agent that moved from previous to state.
func TransitionEventFromRow(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, previous orchd.AgentState, state orchd.TransitionState, now time.Time) (orchd.NotifyEvent, error) {
	event, err := composeBase(ctx, db, row, orchd.AgentState(state), now)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	event.OldState, event.NewState = previous, state
	return orchd.NewNotifyEventTransition(event)
}

// askingEventFromRow is the event for an agent that asked a question: the transition's fields, with
// how many times it has asked and whether orchd gave up on an answer.
func askingEventFromRow(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, previous orchd.AgentState, askCount int64, gaveUp bool, now time.Time) (orchd.NotifyEvent, error) {
	base, err := composeBase(ctx, db, row, orchd.AgentState("asking"), now)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	return orchd.NewNotifyEventAsking(orchd.NotifyEventAsking{
		Agent: base.Agent, AskCount: float64(askCount), Cost: base.Cost, CtxPercent: base.CtxPercent,
		DispatchId: base.DispatchId, FilesTouched: base.FilesTouched, GaveUp: gaveUp, Holder: base.Holder,
		Host: base.Host, Key: base.Key, LastError: base.LastError, LastText: base.LastText, Model: base.Model,
		Name: base.Name, NewState: orchd.NotifyEventAskingNewStateAsking, OldState: previous,
		Reason: base.Reason, Space: base.Space, SpawnedBy: base.SpawnedBy, SpawnedByLabel: base.SpawnedByLabel,
		Tab: base.Tab, Task: base.Task, Tokens: base.Tokens, Ts: base.Ts,
	})
}

// HarnessEventFromReport returns the event orchd publishes for one event a harness's extension reported, its summary cut at summaryChars.
func HarnessEventFromReport(ctx context.Context, db *store.Store, key string, reported ReportedHarnessEvent, summaryChars int) (orchd.NotifyEvent, error) {
	view, err := db.AgentView(ctx, types.AgentId(key))
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	if view == nil {
		return orchd.NotifyEvent{}, fmt.Errorf("agent %s does not exist", key)
	}
	var holder, space, spawnedBy, spawnedByLabel string
	if view.HeldBy != nil {
		holder = view.HeldBy.OrchId
	}
	if view.Environment.Space.Set {
		space = view.Environment.Space.Value
	}
	if view.SpawnedBy.Set {
		spawnedBy = view.SpawnedBy.Value
	}
	if view.SpawnedByName.Set {
		spawnedByLabel = view.SpawnedByName.Value
	}
	return orchd.NewNotifyEventHarness(orchd.NotifyEventHarness{
		Agent: orchd.Some(view.Name), Event: reported.Event, Holder: holder, Host: view.Environment.Host, Key: key,
		Name: orchd.PatchSetOrReset(stringPointer(view.Name)), NewState: orchd.NotifyEventHarnessNewStateHarness,
		Space: space, SpawnedBy: spawnedBy, SpawnedByLabel: spawnedByLabel,
		Summary: text.Truncate(util.Collapse(reported.Summary), summaryChars), Ts: time.UnixMilli(int64(reported.At)).UTC().Format("2006-01-02T15:04:05.000Z"),
	})
}
