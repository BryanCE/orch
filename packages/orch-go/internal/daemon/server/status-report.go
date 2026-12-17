package server

import (
	"context"
	"encoding/json"

	"fmt"
	"maps"
	"slices"
	"strings"

	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// statusLog tracks the last status rows written to history, per store.
type statusLog struct {
	mu   sync.Mutex
	rows map[*store.Store]map[string]orchd.AgentStatusRow
}

// NewStatusLog constructs an empty status log owner.
func NewStatusLog() *statusLog {
	return &statusLog{rows: make(map[*store.Store]map[string]orchd.AgentStatusRow)}
}

// loggedFields is the row fields a history line can hold, each in its JSON text. The agent id and the
// update time are not among them: the line's `ts` and its directory already say them.
func loggedFields(row orchd.AgentStatusRow) (map[string]json.RawMessage, error) {
	texts := map[string]orchd.Optional[string]{
		"state":          orchd.Some(row.State),
		"lastError":      row.LastError,
		"modelProvider":  row.ModelProvider,
		"modelId":        row.ModelId,
		"thinking":       row.Thinking,
		"task":           row.Task,
		"dispatchId":     row.DispatchId,
		"lastText":       row.LastText,
		"currentFile":    row.CurrentFile,
		"filesTouched":   row.FilesTouched,
		"sessionPath":    row.SessionPath,
		"sessionId":      row.SessionId,
		"project":        row.Project,
		"extensionHash":  row.ExtensionHash,
		"blockedMessage": row.BlockedMessage,
	}
	numbers := map[string]orchd.Optional[float64]{
		"tokensIn":       row.TokensIn,
		"tokensOut":      row.TokensOut,
		"cacheRead":      row.CacheRead,
		"cacheWrite":     row.CacheWrite,
		"cost":           row.Cost,
		"contextTokens":  row.ContextTokens,
		"contextPercent": row.ContextPercent,
		"turns":          row.Turns,
		"startedAt":      row.StartedAt,
		"finishedAt":     row.FinishedAt,
	}
	fields := make(map[string]json.RawMessage, len(texts)+len(numbers))
	if err := encodeFields(fields, texts); err != nil {
		return nil, err
	}
	if err := encodeFields(fields, numbers); err != nil {
		return nil, err
	}
	return fields, nil
}

// encodeFields writes the JSON text of each value into fields, under the value's name.
func encodeFields[T string | float64](fields map[string]json.RawMessage, values map[string]orchd.Optional[T]) error {
	for name, value := range values {
		encoded, err := json.Marshal(value)
		if err != nil {
			return err
		}
		fields[name] = encoded
	}
	return nil
}

func changedFields(before *orchd.AgentStatusRow, after orchd.AgentStatusRow) (types.JsonRecord, error) {
	old := map[string]json.RawMessage{}
	if before != nil {
		fields, err := loggedFields(*before)
		if err != nil {
			return nil, err
		}
		old = fields
	}
	current, err := loggedFields(after)
	if err != nil {
		return nil, err
	}
	changed := types.JsonRecord{}
	for field, value := range current {
		if previous, held := old[field]; held && string(previous) == string(value) {
			continue
		}
		changed[field] = value
	}
	return changed, nil
}

// logStateChange appends one history line when the agent's state changes: what moved since the last line, and the open question.
func (s *statusLog) logStateChange(ctx context.Context, db *store.Store, book *presence.Book, row orchd.AgentStatusRow, now int64) error {
	s.mu.Lock()
	rows, held := s.rows[db]
	if !held {
		rows = map[string]orchd.AgentStatusRow{}
		s.rows[db] = rows
	}
	logged, wasLogged := rows[row.AgentId]
	if wasLogged && logged.State == row.State {
		s.mu.Unlock()
		return nil
	}
	rows[row.AgentId] = row
	s.mu.Unlock()

	question, err := openQuestionOf(ctx, db, row)
	if err != nil {
		return err
	}
	var before *orchd.AgentStatusRow
	if wasLogged {
		before = &logged
	}
	changed, err := changedFields(before, row)
	if err != nil {
		return err
	}
	stamp, err := json.Marshal(now)
	if err != nil {
		return err
	}
	record := types.JsonRecord{"ts": stamp}
	for field, value := range changed {
		record[field] = value
	}
	if question != nil {
		asked, err := json.Marshal(*question)
		if err != nil {
			return err
		}
		record["question"] = asked
	}
	book.AppendStatusHistory(row.AgentId, record)
	return nil
}

// openQuestionOf is the question an asking agent has pending, or nil when it has none or is not asking.
func openQuestionOf(ctx context.Context, db *store.Store, row orchd.AgentStatusRow) (*string, error) {
	if row.State != "asking" {
		return nil, nil
	}
	pending, err := db.PendingQuestion(ctx, types.AgentId(row.AgentId))
	if err != nil {
		return nil, err
	}
	if pending == nil {
		return nil, nil
	}
	return &pending.Question, nil
}

// recordAdapter gives a run the harness its agent runs on.
func recordAdapter(ctx context.Context, db *store.Store, run *orchd.RunRecord) error {
	view, err := db.AgentView(ctx, types.AgentId(run.AgentKey))
	if err != nil {
		return err
	}
	if view != nil {
		harness := view.HarnessId
		run.Adapter = harness
	}
	return nil
}

func runFromRow(ctx context.Context, db *store.Store, row orchd.AgentStatusRow, now int64) (*orchd.RunRecord, error) {
	if !row.DispatchId.Set || row.State == "idle" {
		return nil, nil
	}
	startedAt := float64(now)
	if row.StartedAt.Set {
		startedAt = row.StartedAt.Value
	}
	run := orchd.RunRecord{DispatchId: row.DispatchId.Value, AgentKey: row.AgentId, State: row.State, StartedAt: startedAt}
	if err := recordAdapter(ctx, db, &run); err != nil {
		return nil, err
	}
	applyRunDetails(&run, row)
	applyRunUsage(&run, row)
	return &run, nil
}

// applyRunDetails copies the model, task, finish, cost, turns and last error of the row onto the run when set.
func applyRunDetails(run *orchd.RunRecord, row orchd.AgentStatusRow) {
	if row.ModelId.Set {
		run.Model = row.ModelId.Value
	}
	if row.Task.Set {
		run.Task = row.Task.Value
	}
	if agentstate.IsRunEndState(orchd.AgentState(row.State)) && row.FinishedAt.Set {
		run.FinishedAt = row.FinishedAt
	}
	if row.Cost.Set {
		run.Cost = row.Cost
	}
	if row.Turns.Set {
		run.Turns = row.Turns
	}
	if row.LastError.Set {
		run.LastError = row.LastError.Value
	}
}

// applyRunUsage copies the token counts of the row onto the run when set.
func applyRunUsage(run *orchd.RunRecord, row orchd.AgentStatusRow) {
	if row.TokensIn.Set {
		run.TokensIn = row.TokensIn
	}
	if row.TokensOut.Set {
		run.TokensOut = row.TokensOut
	}
	if row.CacheRead.Set {
		run.CacheRead = row.CacheRead
	}
	if row.CacheWrite.Set {
		run.CacheWrite = row.CacheWrite
	}
}

// lockWaitKept keeps `waiting` while a harness still reports `working`: its command waits on a lock, and
// only orchd's lock verdict ends `waiting`. Any other state (done, aborted, error) still lands.
func lockWaitKept(ctx context.Context, db *store.Store, key string, patch types.StatusPatch) (types.StatusPatch, error) {
	if patch.State == "" || string(patch.State) != "working" {
		return patch, nil
	}
	held, err := db.SelectAgentStatus(ctx, types.AgentId(key))
	if err != nil {
		return patch, err
	}
	if held == nil || held.State != "waiting" {
		return patch, nil
	}
	waiting := orchd.AgentState("waiting")
	patch.State = waiting
	return patch, nil
}

// requireAgentExists reports an error naming the key when no such agent exists.
func requireAgentExists(ctx context.Context, db *store.Store, key string) error {
	view, err := db.AgentView(ctx, types.AgentId(key))
	if err != nil {
		return err
	}
	if view == nil {
		return fmt.Errorf("agent %s does not exist", key)
	}
	return nil
}

// writeAgentStatus records a status an agent here reports about itself, as Book.RecordAgentStatus
// does, and then wakes the waiters on the agent's status.
func writeAgentStatus(ctx context.Context, state *DaemonState, agent types.HereAgent, patch types.StatusPatch, now int64) (presence.StatusWrite, error) {
	write, err := state.Presence.RecordAgentStatus(ctx, agent, patch, now)
	if err != nil {
		return presence.StatusWrite{}, err
	}
	AgentStatusChanged(state, string(agent.ID))
	return write, nil
}

// WriteAgentState records a status that names no machine, as Book.RecordAgentState does, and then
// wakes the waiters on the agent's status.
func WriteAgentState(ctx context.Context, state *DaemonState, db *store.Store, agentID types.AgentId, patch types.PlaceFreeStatusPatch, now int64) (presence.StatusWrite, error) {
	write, err := state.Presence.RecordAgentState(ctx, agentID, patch, now)
	if err != nil {
		return presence.StatusWrite{}, err
	}
	AgentStatusChanged(state, string(agentID))
	return write, nil
}

// reportAccepted is the answer to a report orchd took.
type reportAccepted struct {
	Ok bool `json:"ok"`
}

// reportIsLate reports whether a status report for this agent was sent by a process that has since
// ended: its row says exited and its process is dead. A relaunched agent has a live process, so its
// reports are taken. An agent with no row is an error.
func reportIsLate(ctx context.Context, db *store.Store, book *presence.Book, key string) (bool, error) {
	if err := requireAgentExists(ctx, db, key); err != nil {
		return false, err
	}
	entry, err := book.PresenceEntry(ctx, types.AgentId(key))
	if err != nil {
		return false, err
	}
	return entry != nil && entry.Status != nil && entry.Status.State == "exited" && entry.Liveness == "dead", nil
}

// AcceptStatusReport records the status an agent's harness reports, logs a change of state, opens or
// updates the agent's run, and publishes the transition.
func AcceptStatusReport(ctx context.Context, state *DaemonState, orchDir types.OrchDir, db *store.Store, prompts *control.Prompts, key string, patch types.StatusPatch, publish func(orchd.NotifyEvent), now int64) (reportAccepted, error) {
	late, err := reportIsLate(ctx, db, state.Presence, key)
	if err != nil {
		return entities.ErrorValue[reportAccepted](err)
	}
	if late {
		return reportAccepted{Ok: true}, nil
	}
	// An agent reports to the orchd on its own host; a report about one elsewhere is refused.
	here, err := processplace.PlaceHere(ctx, state.Here, db, key)
	if err != nil {
		return reportAccepted{}, err
	}
	kept, err := lockWaitKept(ctx, db, key, patch)
	if err != nil {
		return reportAccepted{}, err
	}
	written, err := writeAgentStatus(ctx, state, here, kept, now)
	if err != nil {
		return reportAccepted{}, err
	}
	if err := retypeOnFirstReport(ctx, state, db, prompts, here, written); err != nil {
		return reportAccepted{}, err
	}
	if err := state.StatusLog.logStateChange(ctx, db, state.Presence, written.Current, now); err != nil {
		return reportAccepted{}, err
	}
	upsertReportRun(ctx, state, db, written.Current, now)
	if err := publishReportTransition(ctx, db, written, now, publish); err != nil {
		return reportAccepted{}, err
	}
	return reportAccepted{Ok: true}, nil
}

// retypeOnFirstReport types a prompt again when this is the harness's first report: it says it is ready for input,
// and a prompt typed before then was lost.
func retypeOnFirstReport(ctx context.Context, state *DaemonState, db *store.Store, prompts *control.Prompts, here types.HereAgent, written presence.StatusWrite) error {
	if written.Previous != nil {
		return nil
	}
	return dispatch.RetypeOnReady(ctx, state.Backends, db, prompts, here)
}

// upsertReportRun writes the run the row describes. History is a bystander: a failed run write cannot reject a report.
func upsertReportRun(ctx context.Context, state *DaemonState, db *store.Store, row orchd.AgentStatusRow, now int64) {
	run, err := runFromRow(ctx, db, row, now)
	if err != nil || run == nil {
		return
	}
	settled, err := state.Presence.RunIsSettled(ctx, types.DispatchId(run.DispatchId))
	if err != nil || settled {
		return
	}
	if err := db.UpsertRun(ctx, *run); err != nil {
		reportRunWriteFailure(state, err)
	}
}

// publishReportTransition publishes the event for a state change the report made, when the state moved between valid states.
func publishReportTransition(ctx context.Context, db *store.Store, written presence.StatusWrite, now int64, publish func(orchd.NotifyEvent)) error {
	previous := written.Previous
	if previous == nil || !orchd.AgentState(previous.State).Valid() || !orchd.AgentState(written.Current.State).Valid() || previous.State == written.Current.State {
		return nil
	}
	var event orchd.NotifyEvent
	var err error
	if written.Current.State == "asking" {
		event, err = askingEventFromRow(ctx, db, written.Current, agentstate.ParseAgentState(previous.State), 1, false, time.UnixMilli(now))
	} else {
		event, err = TransitionEventFromRow(ctx, db, written.Current, agentstate.ParseAgentState(previous.State), orchd.TransitionState(written.Current.State), time.UnixMilli(now))
	}
	if err != nil {
		return err
	}
	publish(event)
	return nil
}

// PromptDeliveryValue is the delivery that carried a prompt: what it asked the agent to do, and its id.
type PromptDeliveryValue = struct {
	// Action What the delivery asked the agent to do: dispatch, message or answer.
	Action orchd.ReportPromptBodyDeliveryAction `json:"action"`

	// Id The id of the delivery that carried the prompt.
	Id types.DeliveryId `json:"id"`
}

// PromptDelivery is the delivery that carried a prompt, or nil when the prompt came from somewhere else.
type PromptDelivery = *PromptDeliveryValue

// waitingRun is the run an agent's launch opened and no prompt has started yet.
func waitingRun(row *orchd.AgentStatusRow) orchd.Optional[string] {
	if row != nil && !row.StartedAt.Set {
		return row.DispatchId
	}
	return orchd.Optional[string]{}
}

// runIsOpen reports whether the agent's run started and has not ended. A prompt into it is part of it.
func runIsOpen(ctx context.Context, db *store.Store, row *orchd.AgentStatusRow) (bool, error) {
	if row == nil || !row.DispatchId.Set || !row.StartedAt.Set {
		return false, nil
	}
	run, err := db.SelectRun(ctx, types.DispatchId(row.DispatchId.Value))
	if err != nil {
		return false, err
	}
	return run != nil && !run.FinishedAt.Set && !agentstate.IsRunEndState(orchd.AgentState(run.State)), nil
}

// promptStatus is the status a prompt the agent took opens. A dispatch binds its own id. A message, an
// answer, and a prompt no delivery carried into a run still open keep that run, so the run still ends. Any
// other prompt starts the launch run still waiting, else a run that is no dispatch of orch's. A prompt the
// agent takes clears the lock wait it was in, and a new run clears the last text, the finish and the lock wait.
func promptStatus(ctx context.Context, db *store.Store, key string, prompt string, delivery PromptDelivery, now int64) (types.StatusPatch, error) {
	row, err := db.SelectAgentStatus(ctx, types.AgentId(key))
	if err != nil {
		return types.StatusPatch{}, err
	}
	working := orchd.AgentState("working")
	if delivery == nil {
		open, err := runIsOpen(ctx, db, row)
		if err != nil {
			return types.StatusPatch{}, err
		}
		if open {
			return types.StatusPatch{State: working, BlockedMessage: orchd.PatchReset[string]()}, nil
		}
	} else if delivery.Action != "dispatch" {
		return types.StatusPatch{State: working, BlockedMessage: orchd.PatchReset[string]()}, nil
	}
	task := workerprompt.PrepareWorkerTask(prompt)
	dispatchID := waitingRun(row)
	if delivery != nil {
		dispatchID = orchd.Some(string(delivery.Id))
	}
	startedAt := float64(now)
	return types.StatusPatch{
		State:          working,
		Task:           orchd.PatchSet(task),
		DispatchId:     dispatchID.PatchOrReset(),
		StartedAt:      orchd.PatchSet(startedAt),
		FinishedAt:     orchd.PatchReset[float64](),
		BlockedMessage: orchd.PatchReset[string](),
		LastText:       orchd.PatchReset[string](),
	}, nil
}

// OpenLaunchRun opens the run of the prompt an agent takes at launch, which no dispatch carries: its status
// row holds the run's id, which a harness's status and result reports keep, and the row has no start
// until the agent takes the prompt. The run then outlives the agent.
func OpenLaunchRun(ctx context.Context, state *DaemonState, db *store.Store, key string, prompt string, now int64) error {
	here, err := processplace.PlaceHere(ctx, state.Here, db, key)
	if err != nil {
		return err
	}
	dispatchID := util.RandomUUID()
	task := workerprompt.PrepareWorkerTask(prompt)
	_, err = writeAgentStatus(ctx, state, here, types.StatusPatch{
		DispatchId: orchd.PatchSet(dispatchID),
		Task:       orchd.PatchSet(task),
		StartedAt:  orchd.PatchReset[float64](),
		FinishedAt: orchd.PatchReset[float64](),
	}, now)
	return err
}

// echoedDelivery is the delivery a prompt orchd typed was, once the session reports taking it: that report acks it.
func echoedDelivery(prompts *control.Prompts, key string, prompt string) PromptDelivery {
	typed := prompts.TakeEcho(key, prompt)
	if typed == nil {
		return nil
	}
	action := orchd.ReportPromptBodyDeliveryAction(typed.Kind)
	if typed.Kind == "run" {
		action = "dispatch"
	}
	return &PromptDeliveryValue{Id: typed.ID, Action: action}
}

// requireOwnDispatch refuses a dispatch that is not this agent's own: it binds the run that follows to its
// id. A message or an answer binds nothing, and an answer has no outbox row to check.
func requireOwnDispatch(ctx context.Context, db *store.Store, key string, delivery PromptDelivery) error {
	if delivery.Action != "dispatch" {
		return nil
	}
	row, err := db.SelectOutboxMessage(ctx, types.DeliveryId(delivery.Id))
	if err != nil {
		return err
	}
	run, err := db.SelectRun(ctx, types.DispatchId(delivery.Id))
	if err != nil {
		return err
	}
	if row == nil || row.Target != key || row.Payload.OutboxAction() != "dispatch" || (run != nil && run.AgentKey != key) {
		return fmt.Errorf("delivery %s is not a dispatch for %s", delivery.Id, key)
	}
	return nil
}

// AcceptPromptReport records a prompt the agent took. A bridge names the delivery that carried it; a prompt
// orchd typed is matched to its delivery by its echo.
func AcceptPromptReport(ctx context.Context, state *DaemonState, orchDir types.OrchDir, db *store.Store, prompts *control.Prompts, key string, prompt string, reported PromptDelivery, publish func(orchd.NotifyEvent), now int64) (reportAccepted, error) {
	delivery := reported
	if delivery == nil {
		delivery = echoedDelivery(prompts, key, prompt)
	}
	if delivery != nil {
		if err := requireOwnDispatch(ctx, db, key, delivery); err != nil {
			return reportAccepted{}, err
		}
	}
	status, err := promptStatus(ctx, db, key, prompt, delivery, now)
	if err != nil {
		return reportAccepted{}, err
	}
	return AcceptStatusReport(ctx, state, orchDir, db, prompts, key, status, publish, now)
}

// AcceptResultReport records the result an agent reports and settles the run it belongs to.
func AcceptResultReport(ctx context.Context, state *DaemonState, orchDir types.OrchDir, db *store.Store, key string, result types.ResultReport, now int64) (reportAccepted, error) {
	err := requireAgentExists(ctx, db, key)
	if err != nil {
		return reportAccepted{}, err
	}
	record, err := resultRecord(key, result, now)
	if err != nil {
		return reportAccepted{}, err
	}
	state.Presence.WriteResult(key, record)
	// A harness that never saw the dispatch id reports the result of the run its status row holds.
	dispatchID := result.DispatchId
	if dispatchID.Ptr() == nil {
		held, err := db.SelectAgentStatus(ctx, types.AgentId(key))
		if err != nil {
			return reportAccepted{}, err
		}
		if held != nil {
			dispatchID = held.DispatchId.PatchOrKeep()
		}
	}
	if dispatchID.Ptr() == nil {
		return reportAccepted{Ok: true}, nil
	}
	// History is a bystander: a failed run write cannot reject a report.
	if run, err := runFromResult(ctx, db, types.DispatchId(*dispatchID.Ptr()), key, result, now); err == nil {
		if err := db.UpsertRun(ctx, run); err != nil {
			reportRunWriteFailure(state, err)
		}
	}
	// The run is the stored result, so a wait for it wakes after the run is written.
	AgentStatusChanged(state, key)
	return reportAccepted{Ok: true}, nil
}

func reportRunWriteFailure(state *DaemonState, err error) {
	if logger := state.Services.Logger; logger != nil {
		logger.Error("status.run-write-failed", orchlog.Err(err))
	}
}

// resultRecord is the line a result report writes: its time and its agent, then the report's own fields.
func resultRecord(key string, result types.ResultReport, now int64) (types.PresenceRecord, error) {
	line := NewPresenceLine()
	line.Field("ts")(json.Marshal(now))
	line.Field("key")(json.Marshal(key))
	if !result.Model.IsZero() {
		line.Field("model")(json.Marshal(result.Model))
	}
	if !result.Thinking.IsZero() {
		line.Field("thinking")(json.Marshal(result.Thinking))
	}
	if !result.Task.IsZero() {
		line.Field("task")(json.Marshal(result.Task))
	}
	if !result.DispatchId.IsZero() {
		line.Field("dispatchId")(json.Marshal(result.DispatchId))
	}
	if !result.Tokens.IsZero() {
		line.Field("tokens")(json.Marshal(result.Tokens))
	}
	if !result.Cost.IsZero() {
		line.Field("cost")(json.Marshal(result.Cost))
	}
	if !result.Turns.IsZero() {
		line.Field("turns")(json.Marshal(result.Turns))
	}
	if !result.SessionPath.IsZero() {
		line.Field("sessionPath")(json.Marshal(result.SessionPath))
	}
	line.Field("text")(json.Marshal(result.Text))
	line.Field("finishedAt")(json.Marshal(result.FinishedAt))
	return line.Record()
}

// runFromResult is the settled run one result report describes, on top of what the run's status reports
// recorded: a field the result does not carry keeps the value the working run had.
func runFromResult(ctx context.Context, db *store.Store, dispatchID types.DispatchId, key string, result types.ResultReport, now int64) (orchd.RunRecord, error) {
	recorded, err := db.SelectRun(ctx, dispatchID)
	if err != nil {
		return orchd.RunRecord{}, err
	}
	run := orchd.RunRecord{}
	startedAt := float64(now)
	if recorded != nil {
		run = *recorded
		startedAt = recorded.StartedAt
	}
	var value orchd.JsonValue
	if err := value.FromJsonValue3(result.Text); err != nil {
		return orchd.RunRecord{}, err
	}
	run.DispatchId, run.AgentKey, run.State, run.StartedAt, run.Result = string(dispatchID), key, "done", startedAt, orchd.PatchSet(value)
	if err := recordAdapter(ctx, db, &run); err != nil {
		return orchd.RunRecord{}, err
	}
	finishedAt := result.FinishedAt
	run.FinishedAt = orchd.Some(finishedAt)
	// A field the report leaves out or states as null leaves the run's own value.
	if task, set := result.Task.Value(); set {
		run.Task = task
	}
	if model, set := result.Model.Value(); set {
		run.Model = model.Id
	}
	if tokens, set := result.Tokens.Value(); set {
		run.TokensIn, run.TokensOut, run.CacheRead, run.CacheWrite = orchd.Some(tokens.Input), orchd.Some(tokens.Output), orchd.Some(tokens.CacheRead), orchd.Some(tokens.CacheWrite)
	}
	if cost, set := result.Cost.Value(); set {
		run.Cost = orchd.Some(cost)
	}
	if turns, set := result.Turns.Value(); set {
		run.Turns = orchd.Some(turns)
	}
	return run, nil
}

// livenessTick is a running liveness tick.
type livenessTick struct {
	stop   func()
	passes chan struct{}
}

// Stop ends the tick.
func (t livenessTick) Stop() { t.stop() }

// Pass asks the tick's goroutine for a liveness pass now, without waiting for the interval. A
// request made while a pass runs is kept, so the next pass starts once this one ends; a request
// made while one is already waiting adds nothing, since that pass has not started yet.
func (t livenessTick) Pass() {
	select {
	case t.passes <- struct{}{}:
	default:
	}
}

// StartLivenessTick starts the tick that keeps agents' liveness. An agent is alive while its harness process
// runs. Once it is gone its exit is announced, it is ended unless it still owns a running agent, and its
// rows leave the store `endedRowsMs` after it ended, once nothing points at them; the JSONL history keeps
// what it did.
func StartLivenessTick(ctx context.Context, state *DaemonState, orchDir types.OrchDir, handle *store.Handle, capacity *capacityCache, prompts *control.Prompts, intervalMs func() int64, publish func(orchd.NotifyEvent), logger types.Logger, endedRowsMs func() int64) livenessTick {
	tick := func() error {
		return livenessPass(ctx, state, handle, orchDir, capacity, prompts, publish, logger, endedRowsMs)
	}
	runPass := func() {
		if err := tick(); err != nil {
			logger.Error("tick.liveness.failed", orchlog.Err(err))
		}
	}
	done := make(chan struct{})
	passes := make(chan struct{}, 1)
	var once sync.Once
	// This goroutine alone runs the pass, on the interval and on each request, so passes never overlap.
	go runLivenessLoop(ctx, done, passes, intervalMs, runPass)
	return livenessTick{stop: func() { once.Do(func() { close(done) }) }, passes: passes}
}

// runLivenessLoop runs a pass on each timer tick and on each request on passes, until ctx or done ends it.
func runLivenessLoop(ctx context.Context, done chan struct{}, passes chan struct{}, intervalMs func() int64, runPass func()) {
	timer := time.NewTimer(time.Duration(intervalMs()) * time.Millisecond)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			return
		case <-timer.C:
			runPass()
			timer.Reset(time.Duration(intervalMs()) * time.Millisecond)
		case <-passes:
			runPass()
			drainTimer(timer)
			timer.Reset(time.Duration(intervalMs()) * time.Millisecond)
		}
	}
}

// drainTimer stops the timer and empties its channel if it fired and nobody read it.
func drainTimer(timer *time.Timer) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
}

// livenessPass is one liveness pass: it reopens the store if it was replaced, exits the dead agents,
// releases dead holders, ends the agents that are gone, and reaps their records.
func livenessPass(ctx context.Context, state *DaemonState, handle *store.Handle, orchDir types.OrchDir, capacity *capacityCache, prompts *control.Prompts, publish func(orchd.NotifyEvent), logger types.Logger, endedRowsMs func() int64) error {
	startedAt := state.Clock().UnixMilli()
	if err := reopenStoreIfReplaced(ctx, state, handle, orchDir, logger); err != nil {
		return err
	}
	db := handle.Get()
	probed, err := state.Presence.ProbeAllProcesses(ctx)
	if err != nil {
		return err
	}
	if probed {
		capacity.ForgetCapacity(orchDir)
	}
	held, err := state.Presence.LoadPresence(ctx)
	if err != nil {
		return err
	}
	exited, err := exitDeadAgents(ctx, state, db, held, publish)
	if err != nil {
		return err
	}
	if err := ReleaseDeadHolders(ctx, state.Liveness, db, &state.Waits.Lock); err != nil {
		logger.Error("tick.liveness.failed", orchlog.Err(err))
	}
	ended, err := state.Presence.EndDeadAgents(ctx, state.Clock().UnixMilli())
	if err != nil {
		return err
	}
	if len(ended) > 0 {
		logger.Info("agents.ended", orchlog.Text("agents", strings.Join(ended, ",")))
	}
	reaped, err := state.Presence.ReapDeadAgentRecords(ctx, prompts, endedRowsMs(), state.Clock().UnixMilli())
	if err != nil {
		return err
	}
	if len(reaped) > 0 {
		logger.Info("agents.reaped", orchlog.Text("agents", strings.Join(reaped, ",")))
	}
	logger.Trace("tick.liveness", orchlog.Int("exited", int64(exited)), orchlog.Int("ended", int64(len(ended))), orchlog.Int("reaped", int64(len(reaped))), orchlog.Int("elapsedMs", state.Clock().UnixMilli()-startedAt))
	return nil
}

// reopenStoreIfReplaced reopens the store when it was replaced, and rebuilds what reads through it.
func reopenStoreIfReplaced(ctx context.Context, state *DaemonState, handle *store.Handle, orchDir types.OrchDir, logger types.Logger) error {
	if !handle.StoreReplaced() {
		return nil
	}
	if err := reopenReplacedStore(ctx, &state.Links, handle, orchDir, logger); err != nil {
		return err
	}
	state.Census = entities.NewCensus(state.Backends)
	state.StatusCache = NewStatusCache()
	return nil
}

// exitDeadAgents writes the exited state for each held agent whose process is dead, and publishes its transition.
// It returns how many agents it exited.
func exitDeadAgents(ctx context.Context, state *DaemonState, db *store.Store, held map[string]types.PresenceEntry, publish func(orchd.NotifyEvent)) (int, error) {
	keys := slices.Sorted(maps.Keys(held))
	exited := 0
	for _, key := range keys {
		entry := held[key]
		row := entry.Status
		if row == nil || row.State == "exited" || !orchd.AgentState(row.State).Valid() {
			continue
		}
		if entry.Liveness != "dead" {
			continue
		}
		now := state.Clock().UnixMilli()
		exitedState, finishedAt := orchd.AgentState("exited"), float64(now)
		written, err := WriteAgentState(ctx, state, db, types.AgentId(row.AgentId), types.PlaceFreeStatusPatch{State: exitedState, FinishedAt: orchd.PatchSet(finishedAt)}, now)
		if err != nil {
			return exited, err
		}
		if err := state.StatusLog.logStateChange(ctx, db, state.Presence, written.Current, now); err != nil {
			return exited, err
		}
		exited++
		event, err := TransitionEventFromRow(ctx, db, written.Current, agentstate.ParseAgentState(row.State), orchd.TransitionState("exited"), time.UnixMilli(now))
		if err != nil {
			return exited, err
		}
		publish(event)
	}
	return exited, nil
}
