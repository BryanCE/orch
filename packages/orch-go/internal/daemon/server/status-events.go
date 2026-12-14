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
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// ReportedHarnessEvent is what a harness's extension says about one event of its session: the harness's own name for it, when it happened, and a summary.
type ReportedHarnessEvent struct {
	Event   string  `json:"event"`
	At      float64 `json:"at"`
	Summary string  `json:"summary"`
}

// EventHost returns the host the agent named by key runs on, or nil when no agent with that id is held in the store.
func EventHost(ctx context.Context, db *store.Store, key string) (*orchd.HostIdentity, error) {
	view, err := db.AgentView(ctx, key)
	if err != nil || view == nil {
		return nil, err
	}
	host := view.Environment.Host
	return &host, nil
}

// HeldAgentHost returns the host of an agent the caller read from a row that references it.
func HeldAgentHost(ctx context.Context, db *store.Store, key string) (orchd.HostIdentity, error) {
	host, err := EventHost(ctx, db, key)
	if err != nil {
		return orchd.HostIdentity{}, err
	}
	if host == nil {
		return orchd.HostIdentity{}, fmt.Errorf("%s names no agent the store holds", key)
	}
	return *host, nil
}

func tokensOf(row orchd.AgentStatusRow) *orchd.TokenTotals {
	if row.TokensIn == nil && row.TokensOut == nil && row.CacheRead == nil && row.CacheWrite == nil {
		return nil
	}
	result := &orchd.TokenTotals{}
	if row.TokensIn != nil {
		result.Input = row.TokensIn
	}
	if row.TokensOut != nil {
		result.Output = row.TokensOut
	}
	if row.CacheRead != nil {
		result.CacheRead = row.CacheRead
	}
	if row.CacheWrite != nil {
		result.CacheWrite = row.CacheWrite
	}
	return result
}

type transitionBase struct {
	Key            string             `json:"key"`
	Host           orchd.HostIdentity `json:"host"`
	Space          *string            `json:"space,omitempty"`
	Agent          *string            `json:"agent"`
	Name           *string            `json:"name"`
	DispatchId     *string            `json:"dispatchId,omitempty"`
	SpawnedBy      *string            `json:"spawnedBy,omitempty"`
	Holder         *string            `json:"holder,omitempty"`
	SpawnedByLabel *string            `json:"spawnedByLabel,omitempty"`
	Tab            *string            `json:"tab"`
	Model          *string            `json:"model"`
	Ts             string             `json:"ts"`
	Task           *string            `json:"task,omitempty"`
	Cost           *float64           `json:"cost,omitempty"`
	LastError      *string            `json:"lastError,omitempty"`
	LastText       *string            `json:"lastText,omitempty"`
	Reason         *string            `json:"reason,omitempty"`
	CtxPercent     *float64           `json:"ctxPercent,omitempty"`
	Tokens         *orchd.TokenTotals `json:"tokens,omitempty"`
	FilesTouched   *[]string          `json:"filesTouched,omitempty"`
}

func composeBase(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, state orchd.AgentState, now time.Time) (transitionBase, error) {
	key := row.AgentId
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return transitionBase{}, err
	}
	var holder, space, spawnedBy, spawnedByLabel, name *string
	var host orchd.HostIdentity
	var agent string
	if view != nil {
		host = view.Environment.Host
		holder = nil
		if view.HeldBy != nil {
			holder = &view.HeldBy.OrchId
		}
		space = view.Environment.Space
		spawnedBy = view.SpawnedBy
		spawnedByLabel = view.SpawnedByName
		name = &view.Name
		agent = view.Name
	} else {
		host, err = HeldAgentHost(ctx, db, key)
		if err != nil {
			return transitionBase{}, err
		}
		space = nil
		agent = notify.AbstractAgentLabel("space", key)
	}
	var question *string
	if state == orchd.AgentState("asking") {
		pending, err := db.PendingQuestion(ctx, key)
		if err != nil {
			return transitionBase{}, err
		}
		if pending != nil {
			question = &pending.Question
		}
	}
	if question == nil {
		question = row.BlockedMessage
	}
	var task *string
	if state == orchd.AgentState("asking") && question != nil && *question != "" {
		value := "Q: " + text.Truncate(util.Collapse(*question), 80)
		task = &value
	} else if row.Task != nil {
		value := text.Truncate(util.Collapse(workerprompt.StripWorkerHeader(*row.Task)), 80)
		if value != "" {
			task = &value
		}
	}
	lastError, lastText := collapsed(row.LastError), collapsed(row.LastText)
	var reason *string
	switch state {
	case orchd.AgentState("error"), orchd.AgentState("aborted"):
		reason = lastError
	case orchd.AgentState("blocked"), orchd.AgentState("asking"):
		if question != nil && *question != "" {
			value := util.Collapse(*question)
			reason = &value
		}
	}
	var model *string
	if row.ModelId != nil && *row.ModelId != "" {
		value := policy.ModelSpec(*row.ModelId, row.Thinking)
		model = &value
	}
	files := store.FilesTouchedOf(row)
	var touched *[]string
	if len(files) != 0 {
		touched = &files
	}
	var dispatch *string
	if row.DispatchId != nil && *row.DispatchId != "" {
		dispatch = row.DispatchId
	}
	return transitionBase{Key: key, Host: host, Space: text.NonEmpty(space), Agent: stringPointer(agent), Name: name, DispatchId: dispatch, SpawnedBy: text.NonEmpty(spawnedBy), Holder: text.NonEmpty(holder), SpawnedByLabel: text.NonEmpty(spawnedByLabel), Tab: nil, Model: model, Ts: now.UTC().Format("2006-01-02T15:04:05.000Z"), Task: task, Cost: row.Cost, LastError: lastError, LastText: lastText, Reason: reason, CtxPercent: row.ContextPercent, Tokens: tokensOf(row), FilesTouched: touched}, nil
}

func collapsed(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	result := util.Collapse(*value)
	return &result
}

// TransitionEventFromRow composes a transition event from the agent_status row.
func TransitionEventFromRow(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, previous orchd.AgentState, state orchd.TransitionState, now time.Time) (orchd.NotifyEvent, error) {
	base, err := composeBase(ctx, db, row, orchd.AgentState(state), now)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	return orchd.NewNotifyEventTransition(orchd.NotifyEventTransition{
		Agent: base.Agent, Cost: base.Cost, CtxPercent: base.CtxPercent, DispatchId: base.DispatchId,
		FilesTouched: base.FilesTouched, Holder: base.Holder, Host: base.Host, Key: base.Key,
		LastError: base.LastError, LastText: base.LastText, Model: base.Model, Name: orchd.PatchSetOrReset(base.Name),
		NewState: state, OldState: previous, Reason: base.Reason, Space: base.Space, SpawnedBy: base.SpawnedBy,
		SpawnedByLabel: base.SpawnedByLabel, Tab: base.Tab, Task: base.Task, Tokens: base.Tokens, Ts: base.Ts,
	})
}

// AskingEventFromRow composes an asking event from the agent_status row.
func AskingEventFromRow(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, previous orchd.AgentState, askCount int64, gaveUp bool, now time.Time) (orchd.NotifyEvent, error) {
	base, err := composeBase(ctx, db, row, orchd.AgentState("asking"), now)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	return orchd.NewNotifyEventAsking(orchd.NotifyEventAsking{
		Agent: base.Agent, AskCount: float64(askCount), Cost: base.Cost, CtxPercent: base.CtxPercent,
		DispatchId: base.DispatchId, FilesTouched: base.FilesTouched, GaveUp: gaveUp, Holder: base.Holder,
		Host: base.Host, Key: base.Key, LastError: base.LastError, LastText: base.LastText, Model: base.Model,
		Name: orchd.PatchSetOrReset(base.Name), NewState: orchd.NotifyEventAskingNewStateAsking, OldState: previous,
		Reason: base.Reason, Space: base.Space, SpawnedBy: base.SpawnedBy, SpawnedByLabel: base.SpawnedByLabel,
		Tab: base.Tab, Task: base.Task, Tokens: base.Tokens, Ts: base.Ts,
	})
}

// HarnessEventFromReport returns the event orchd publishes for one event a harness's extension reported, its summary cut at summaryChars.
func HarnessEventFromReport(ctx context.Context, db *store.Store, key string, reported ReportedHarnessEvent, summaryChars int) (orchd.NotifyEvent, error) {
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	if view == nil {
		return orchd.NotifyEvent{}, fmt.Errorf("agent %s does not exist", key)
	}
	var holder *string
	if view.HeldBy != nil {
		holder = text.NonEmpty(&view.HeldBy.OrchId)
	}
	return orchd.NewNotifyEventHarness(orchd.NotifyEventHarness{
		Agent: stringPointer(view.Name), Event: reported.Event, Holder: holder, Host: view.Environment.Host, Key: key,
		Model: nil, Name: orchd.PatchSetOrReset(stringPointer(view.Name)), NewState: orchd.NotifyEventHarnessNewStateHarness,
		Space: view.Environment.Space, SpawnedBy: text.NonEmpty(view.SpawnedBy), SpawnedByLabel: text.NonEmpty(view.SpawnedByName),
		Summary: text.Truncate(util.Collapse(reported.Summary), summaryChars), Tab: nil,
		Ts: time.UnixMilli(int64(reported.At)).UTC().Format("2006-01-02T15:04:05.000Z"),
	})
}
