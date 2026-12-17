package server

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// storeOf is the store orchd holds.
func storeOf(state *DaemonState) *store.Store {
	return state.Store.Get()
}

// emitter publishes one event, and fails when the publishing does.
type emitter func(event orchd.NotifyEvent) error

func agentIdle(entry orchd.PresenceEntry) bool {
	if entry.Liveness != "alive" || entry.Status == nil {
		return false
	}
	state := orchd.AgentState(entry.Status.State)
	return state == orchd.AgentStateIdle || state == orchd.AgentStateDone
}

// idleRunner is one idle process, and the agent orch minted for it.
type idleRunner struct {
	entry   orchd.PresenceEntry
	agentID types.AgentId
}

// runnerOf is the agent behind an idle process, or nil when orch has no live row for it. A
// process with no row belongs to no pack, so no scope reaches it and no queued task may go to it.
func runnerOf(ctx context.Context, db *store.Store, entry orchd.PresenceEntry) (*idleRunner, error) {
	if !shared.IsAgentId(entry.Key) {
		return nil, nil
	}
	view, err := db.AgentView(ctx, types.AgentId(entry.Key))
	if err != nil {
		return nil, err
	}
	if view == nil || view.EndedAt.Set {
		return nil, nil
	}
	return &idleRunner{entry: entry, agentID: types.AgentId(entry.Key)}, nil
}

// sortedPresence is every presence entry, in the order of their keys.
func sortedPresence(presenceByKey map[string]orchd.PresenceEntry) []orchd.PresenceEntry {
	keys := slices.Sorted(maps.Keys(presenceByKey))
	entries := make([]orchd.PresenceEntry, len(keys))
	for index, key := range keys {
		entries[index] = presenceByKey[key]
	}
	return entries
}

// runnersByAgent is every live process orch has a row for, addressable by the id its attempts carry.
func runnersByAgent(ctx context.Context, db *store.Store, presenceByKey map[string]orchd.PresenceEntry) (map[string]idleRunner, error) {
	runners := map[string]idleRunner{}
	for _, entry := range sortedPresence(presenceByKey) {
		runner, err := runnerOf(ctx, db, entry)
		if err != nil {
			return nil, err
		}
		if runner != nil {
			runners[string(runner.agentID)] = *runner
		}
	}
	return runners, nil
}

// currentAttempt is the task's latest attempt, or nil when it has none.
func currentAttempt(task orchd.Task) *orchd.TaskAttempt {
	if len(task.Attempts) == 0 {
		return nil
	}
	return &task.Attempts[len(task.Attempts)-1]
}

// statusStamp is what an agent's reported status says about the dispatch it answers.
type statusStamp struct {
	DispatchId orchd.Optional[types.DispatchId]
	UpdatedAt  orchd.Optional[float64]
}

func stampOf(entry orchd.PresenceEntry) *statusStamp {
	if entry.Status == nil {
		return nil
	}
	updatedAt := entry.Status.UpdatedAt
	return &statusStamp{DispatchId: orchd.Maybe(types.DispatchId(entry.Status.DispatchId.Value), entry.Status.DispatchId.Set), UpdatedAt: orchd.Some(updatedAt)}
}

// statusSpeaksForTask is true when the agent's reported status speaks for THIS task's dispatch:
// the ids match, or the bridge reports none at all (hook-based harnesses cannot attribute one). A
// status carrying a DIFFERENT id is another prompt's, an orchestrator's own dispatch, say, and
// settling from it is how results crossed wires.
func statusSpeaksForTask(status *statusStamp, task orchd.Task) bool {
	if status == nil {
		return false
	}
	attempt := currentAttempt(task)
	// A status reported before this attempt began is the agent's previous prompt's.
	if attempt != nil && status.UpdatedAt.Set && status.UpdatedAt.Value < attempt.Since {
		return false
	}
	if !status.DispatchId.Set {
		return true
	}
	return attempt != nil && status.DispatchId.Value == types.DispatchId(attempt.DispatchId)
}

func buildTaskHeader(ctx context.Context, state *DaemonState, view *orchd.AgentView, options types.WorkOptions, runnerID *types.AgentId) (string, error) {
	db := storeOf(state)
	spawnerRepliable, err := spawnerCanReply(ctx, state, view)
	if err != nil {
		return "", err
	}
	headerContext := types.WorkerHeaderContext{
		WorkerCallerContext: orchd.WorkerCallerContext{SpawnerRepliable: orchd.Some(spawnerRepliable)},
	}
	if err := applyWorkerRules(ctx, state, options, runnerID, &headerContext); err != nil {
		return "", err
	}
	extension, err := agentExtensionFor(ctx, db, state, view)
	if err != nil {
		return "", err
	}
	applyViewEnvironment(view, &headerContext)
	if runnerID != nil {
		if err := applyStoredReadOnly(ctx, db, *runnerID, &headerContext); err != nil {
			return "", err
		}
	}
	return workerprompt.WorkerHeaderFor(state.Getenv, extension, headerContext), nil
}

// spawnerCanReply is true when the agent's spawner is still writing live presence and so can receive the reply.
// The daemon is not the agent's spawner; provenance names it, and a presence key is that spawner's minted id.
func spawnerCanReply(ctx context.Context, state *DaemonState, view *orchd.AgentView) (bool, error) {
	if view == nil || !view.SpawnedBy.Set {
		return false, nil
	}
	return state.Liveness.AgentIsLive(ctx, types.AgentId(view.SpawnedBy.Value), nil)
}

// applyWorkerRules sets the worker rules from the settings of the project the runner works in.
func applyWorkerRules(ctx context.Context, state *DaemonState, options types.WorkOptions, runnerID *types.AgentId, headerContext *types.WorkerHeaderContext) error {
	var directory orchd.Optional[string]
	if runnerID != nil {
		found, err := AgentProjectDirectory(ctx, state, *runnerID)
		if err != nil {
			return err
		}
		directory = found
	}
	project, err := options.SettingsFor(directory)
	if err != nil {
		return err
	}
	valid, err := settings.ValidProjectSettings(project)
	if err != nil {
		return err
	}
	headerContext.WorkerRules = workerprompt.WorkerRules(valid)
	return nil
}

// agentExtensionFor is the extension role of the agent's harness, or nil when its harness has no adapter.
func agentExtensionFor(ctx context.Context, db *store.Store, state *DaemonState, view *orchd.AgentView) (*types.ExtensionRole, error) {
	if view == nil || view.HarnessId == "" {
		return nil, nil
	}
	adapter, found := adapters.GetAdapter(types.AdapterId(view.HarnessId), state.PackageRoot(), state.Presence)
	if !found {
		return nil, nil
	}
	role, err := db.AgentExtension(ctx, types.AgentId(view.Id), *adapter)
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// applyViewEnvironment copies the agent's working directory and worktree branch into the header.
func applyViewEnvironment(view *orchd.AgentView, headerContext *types.WorkerHeaderContext) {
	if view == nil {
		return
	}
	headerContext.Cwd = view.Environment.Cwd
	if view.Environment.Branch.Set {
		headerContext.WorktreeBranch = view.Environment.Branch.Value
	}
}

// applyStoredReadOnly copies the stored read-only flag of the runner into the header.
func applyStoredReadOnly(ctx context.Context, db *store.Store, runnerID types.AgentId, headerContext *types.WorkerHeaderContext) error {
	stored, err := storedHeaderContext(ctx, runnerID, db)
	if err != nil {
		return err
	}
	headerContext.ReadOnly = stored.ReadOnly
	return nil
}

// taskDispatch is a prompt ready to go to an agent, the id it travels under, and the log of its dispatch.
type taskDispatch struct {
	prompt     string
	dispatchID types.DispatchId
	log        types.Logger
}

func prepareTaskDispatch(ctx context.Context, state *DaemonState, options types.WorkOptions, entry orchd.PresenceEntry, task orchd.Task) (taskDispatch, error) {
	// The key is the identity; everything else about the agent is COMPOSED from
	// the tables that own each fact, never decoded out of the address.
	var runnerID *types.AgentId
	if attempt := currentAttempt(task); attempt != nil {
		id := types.AgentId(attempt.AgentId)
		runnerID = &id
	} else if shared.IsAgentId(entry.Key) {
		id := types.AgentId(entry.Key)
		runnerID = &id
	}
	var view *orchd.AgentView
	if runnerID != nil {
		found, err := storeOf(state).AgentView(ctx, *runnerID)
		if err != nil {
			return taskDispatch{}, err
		}
		view = found
	}
	header, err := buildTaskHeader(ctx, state, view, options, runnerID)
	if err != nil {
		return taskDispatch{}, err
	}
	prompt := header + "\n\n" + task.Text
	// The claim's dispatch id rides every attempt: the bridge acks per id, so a
	// retry of the same id can never deliver the prompt twice, and the agent's
	// status/result echo the id the settle path verifies against.
	var dispatchID types.DispatchId
	if attempt := currentAttempt(task); attempt != nil {
		dispatchID = types.DispatchId(attempt.DispatchId)
	} else {
		dispatchID = types.DispatchId(util.RandomUUID())
	}
	correlated := options.Logger.ForCorrelation(types.CorrelationId(dispatchID))
	log := correlated
	if runnerID != nil {
		log = correlated.ForAgent(*runnerID)
	}
	return taskDispatch{prompt: prompt, dispatchID: dispatchID, log: log}, nil
}

// reportTaskDelivery says where the task's prompt went: the agent's outbox or its input. Its status reports say the rest.
func reportTaskDelivery(ctx context.Context, state *DaemonState, options types.WorkOptions, entry orchd.PresenceEntry, task orchd.Task, ack types.DeliveryAck) error {
	view, err := storeOf(state).AgentView(ctx, types.AgentId(entry.Key))
	if err != nil {
		return err
	}
	var name orchd.Optional[string]
	if view != nil {
		name = orchd.Some(view.Name)
	}
	return shared.WriteDelivery(os.Stdout, orchd.DispatchOutput{
		Target: entry.Key,
		Name:   shared.DisplayName(name, entry.Key),
		Action: orchd.DispatchOutputAction("task"),
		Id:     task.Id,
		Ack:    ack,
	}, shared.DeliveryOptions{JSON: options.JSON.Set && options.JSON.Value})
}

// dispatchTask sends a task's prompt to its agent once, through its outbox. A delivery that fails
// returns to the caller, which settles the task.
func dispatchTask(ctx context.Context, state *DaemonState, options types.WorkOptions, entry orchd.PresenceEntry, task orchd.Task) error {
	prepared, err := prepareTaskDispatch(ctx, state, options, entry, task)
	if err != nil {
		return err
	}
	prepared.log.Info("dispatch.delivering", orchlog.Text("target", entry.Key), orchlog.Text("handle", entry.Key))
	ack, err := options.Deliver(entry.Key, prepared.prompt, string(prepared.dispatchID))
	if err != nil {
		return err
	}
	return reportTaskDelivery(ctx, state, options, entry, task, ack)
}

// taskTimestamp is a task's update time as an event stamps it: ISO with milliseconds, from the task's date
// text or its epoch milliseconds.
func taskTimestamp(updatedAt string) string {
	const layout = "2006-01-02T15:04:05.000Z"
	if parsed, err := time.Parse(time.RFC3339Nano, updatedAt); err == nil {
		return parsed.UTC().Format(layout)
	}
	if millis, err := strconv.ParseInt(updatedAt, 10, 64); err == nil {
		return time.UnixMilli(millis).UTC().Format(layout)
	}
	return updatedAt
}

// emitTaskEvent emits the event of task's move from oldState to its state now.
func emitTaskEvent(ctx context.Context, thisHost hosts.Here, db *store.Store, entry orchd.PresenceEntry, task orchd.Task, oldState orchd.TaskState, lastError orchd.Optional[string], emit emitter) error {
	event, err := taskEvent(ctx, thisHost, db, entry, task, oldState, task.State, lastError)
	if err != nil {
		return err
	}
	return emit(event)
}

func taskEvent(ctx context.Context, thisHost hosts.Here, db *store.Store, entry orchd.PresenceEntry, task orchd.Task, oldState, newState orchd.TaskState, lastError orchd.Optional[string]) (orchd.NotifyEvent, error) {
	view, err := db.AgentView(ctx, types.AgentId(entry.Key))
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	var space string
	spaceLabel := "space"
	if task.ScopeSpaceId.Set {
		space = task.ScopeSpaceId.Value
		spaceLabel = space
	}
	var name *string
	if view != nil {
		name = &view.Name
	}
	lastErrorText := ""
	if lastError.Set {
		lastErrorText = lastError.Value
	}
	// A task is held by this orchd: its event names the enqueuer's host while the store holds
	// the enqueuer, and this orchd's own host once it does not.
	host, err := eventHost(ctx, db, task.EnqueuedBy)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	if host == nil {
		own, err := thisHost.Identity()
		if err != nil {
			return orchd.NotifyEvent{}, err
		}
		host = &own
	}
	agent := notify.AbstractAgentLabel(spaceLabel, entry.Key)
	if name != nil {
		agent = *name
	}
	// Cq4: the lifecycle/result event belongs to the enqueuer, not the runner.
	return orchd.NewNotifyEventTask(orchd.NotifyEventTask{
		Key: task.EnqueuedBy, Host: *host, Space: space, Agent: orchd.Some(agent), Name: orchd.PatchSetOrReset(name),
		OldState: oldState, NewState: newState, Task: task.Text,
		Ts: taskTimestamp(task.UpdatedAt), LastError: lastErrorText,
	})
}

func settleClaimedTasks(ctx context.Context, state *DaemonState, install types.GlobalSettings, emit emitter, logger types.Logger) error {
	db := storeOf(state)
	presenceByKey, err := state.Presence.LoadPresence(ctx)
	if err != nil {
		return err
	}
	runners, err := runnersByAgent(ctx, db, presenceByKey)
	if err != nil {
		return err
	}
	tasks, err := queue.ListTasks(ctx, db, state.Clock())
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if err := settleOneClaimedTask(ctx, state, install, emit, logger, runners, task); err != nil {
			return err
		}
	}
	return nil
}

// settleOneClaimedTask settles one claimed task from the status its agent reported, or closes it when the agent is gone.
func settleOneClaimedTask(ctx context.Context, state *DaemonState, install types.GlobalSettings, emit emitter, logger types.Logger, runners map[string]idleRunner, task orchd.Task) error {
	if task.State != orchd.TaskStateClaimed {
		return nil
	}
	attempt := currentAttempt(task)
	if attempt == nil {
		return nil
	}
	runner, held := runners[attempt.AgentId]
	// Failure closes this attempt. Scope, not the former runner, decides where
	// a retry may land; pack work therefore survives one member disappearing.
	if !held || runner.entry.Liveness == "dead" {
		return failOrphanedClaim(ctx, state, task, attempt, runner, held, emit)
	}
	if !statusSpeaksForTask(stampOf(runner.entry), task) {
		return nil
	}
	return settleReportedStatus(ctx, state, install, emit, logger, runner.entry, task)
}

// failOrphanedClaim closes a claim whose agent is gone, and tells the enqueuer when the agent is still known.
func failOrphanedClaim(ctx context.Context, state *DaemonState, task orchd.Task, attempt *orchd.TaskAttempt, runner idleRunner, held bool, emit emitter) error {
	db := storeOf(state)
	settled, err := queue.RecordTaskFailure(ctx, db, state.Clock(), task.Id, fmt.Sprintf("claiming agent %s is gone", attempt.AgentId))
	if err != nil {
		return err
	}
	if !held {
		return nil
	}
	return emitTaskEvent(ctx, state.Here, db, runner.entry, settled, task.State, attempt.Error, emit)
}

// settleReportedStatus settles a task by the done or error status its agent reported.
func settleReportedStatus(ctx context.Context, state *DaemonState, install types.GlobalSettings, emit emitter, logger types.Logger, agent orchd.PresenceEntry, task orchd.Task) error {
	status := agent.Status
	if status == nil {
		return nil
	}
	switch orchd.AgentState(status.State) {
	case orchd.AgentStateDone:
		return settleDoneTask(ctx, state, install, emit, logger, agent, task)
	case orchd.AgentStateError:
		failure := "agent reported error"
		if status.LastError.Set {
			failure = status.LastError.Value
		}
		return settleError(ctx, state, install, task, failure, agent, emit, logger)
	case orchd.AgentStateIdle, orchd.AgentStateWorking, orchd.AgentStateWaiting, orchd.AgentStateBlocked,
		orchd.AgentStateAsking, orchd.AgentStateAborted, orchd.AgentStateExited, orchd.AgentStateUnknown:
		return nil
	}
	return nil
}

// settleDoneTask records a task as done with the result its agent reported, and emits the move.
func settleDoneTask(ctx context.Context, state *DaemonState, install types.GlobalSettings, emit emitter, logger types.Logger, agent orchd.PresenceEntry, task orchd.Task) error {
	db := storeOf(state)
	var result json.RawMessage
	if agent.Result.Set {
		encoded, err := json.Marshal(agent.Result.Value)
		if err != nil {
			return err
		}
		result = encoded
	}
	return settleTask(ctx, state, install, logger, agent, task, orchd.Optional[string]{}, emit, func() (orchd.Task, error) {
		return queue.RecordTaskDone(ctx, db, state.Clock(), task.Id, result)
	})
}

// settleTask records one settled task through record, reports it, and emits the move with its failure.
func settleTask(ctx context.Context, state *DaemonState, install types.GlobalSettings, logger types.Logger, agent orchd.PresenceEntry, task orchd.Task, failure orchd.Optional[string], emit emitter, record func() (orchd.Task, error)) error {
	db := storeOf(state)
	settled, err := settleAndReport(ctx, state.Here, state.Wake, db, install, types.TaskId(task.Id), logger, state.Clock, record)
	if err != nil {
		return err
	}
	return emitTaskEvent(ctx, state.Here, db, agent, settled, task.State, failure, emit)
}

// questionReaskState is what the loop remembers about one open question it asked again.
type questionReaskState struct {
	LastAskedAt int64
	AskCount    int64
	GaveUp      bool
}

// reaskQuestionsOptions are the open questions, the clock, the policy and the memory reaskQuestions decides with.
type reaskQuestionsOptions struct {
	Questions  []store.PendingQuestionRow
	NowMs      int64
	IntervalMs int64
	Limit      int64
	State      map[string]questionReaskState
	Emit       func(question store.PendingQuestionRow, askCount int64, gaveUp bool)
}

// reaskQuestions decides which open questions need another asking event. The store and clock are
// injected so this policy remains deterministic and does not sleep in its tests.
func reaskQuestions(options reaskQuestionsOptions) {
	pending := map[string]bool{}
	for _, question := range options.Questions {
		pending[string(question.ID)] = true
	}
	for id := range options.State {
		if !pending[id] {
			delete(options.State, id)
		}
	}
	for _, question := range options.Questions {
		current, known := options.State[string(question.ID)]
		if !known {
			current = questionReaskState{LastAskedAt: question.AskedAt, AskCount: 1, GaveUp: false}
		}
		options.State[string(question.ID)] = current
		if current.GaveUp || options.NowMs-current.LastAskedAt < options.IntervalMs {
			continue
		}
		askCount := min(current.AskCount+1, options.Limit)
		gaveUp := askCount >= options.Limit
		options.State[string(question.ID)] = questionReaskState{LastAskedAt: options.NowMs, AskCount: askCount, GaveUp: gaveUp}
		options.Emit(question, askCount, gaveUp)
	}
}

func reaskEvent(ctx context.Context, db *store.Store, question store.PendingQuestionRow, nowMs int64, askCount int64, gaveUp bool) (*orchd.NotifyEvent, error) {
	status, err := db.SelectAgentStatus(ctx, question.AgentID)
	if err != nil {
		return nil, err
	}
	if status == nil {
		return nil, nil
	}
	event, err := askingEventFromRow(ctx, db, *status, orchd.AgentStateAsking, askCount, gaveUp, time.UnixMilli(nowMs))
	if err != nil {
		return nil, err
	}
	asking, err := orchd.ExpectNotifyEvent[orchd.NotifyEventAsking](event)
	if err != nil {
		return nil, err
	}
	task := "Q: " + question.Question
	asking.Task = task
	asked, err := orchd.NewNotifyEventAsking(asking)
	if err != nil {
		return nil, err
	}
	return &asked, nil
}

func settleAndReport(ctx context.Context, thisHost hosts.Here, wake *wakeSignal, db *store.Store, install types.GlobalSettings, taskID types.TaskId, logger types.Logger, clock func() time.Time, record func() (orchd.Task, error)) (orchd.Task, error) {
	settled, err := record()
	if err != nil {
		return orchd.Task{}, err
	}
	if err := deliverTaskResult(ctx, thisHost, wake, db, &install, taskID, clock(), logger); err != nil {
		return orchd.Task{}, err
	}
	return settled, nil
}

func settleError(ctx context.Context, state *DaemonState, install types.GlobalSettings, task orchd.Task, failure string, entry orchd.PresenceEntry, emit emitter, logger types.Logger) error {
	db := storeOf(state)
	return settleTask(ctx, state, install, logger, entry, task, orchd.Some(failure), emit, func() (orchd.Task, error) {
		return queue.RecordTaskFailure(ctx, db, state.Clock(), task.Id, failure)
	})
}

// assignTask pushes a claimed task to its agent. The task stays this agent's until a status report
// settles it (done or error) or the agent dies: no timer decides it.
func assignTask(ctx context.Context, state *DaemonState, options types.WorkOptions, entry orchd.PresenceEntry, task orchd.Task, emit emitter) error {
	var dispatched error
	if options.Dispatch != nil {
		dispatched = options.Dispatch(entry, task)
	} else {
		dispatched = dispatchTask(ctx, state, options, entry, task)
	}
	if dispatched == nil {
		return nil
	}
	db := storeOf(state)
	current, err := queue.RequireTask(ctx, db, state.Clock(), task.Id)
	if err != nil {
		return err
	}
	install, err := options.Settings.Current()
	if err != nil {
		return err
	}
	return settleError(ctx, state, install, current, "Error: "+dispatched.Error(), entry, emit, options.Logger)
}

// aborted reports whether the work was told to stop.
func aborted(ctx context.Context, options types.WorkOptions) bool {
	return ctx.Err() != nil || (options.Signal != nil && options.Signal.Err() != nil)
}

// anySwept reports whether a sweep removed anything.
func anySwept(counts types.SweepCounts) bool {
	return counts.Queue > 0 || counts.Outbox > 0 || counts.ControlOutcomes > 0 || counts.Events > 0 || counts.Runs > 0 || counts.EndedAgents > 0 || counts.Logs > 0
}

func waitForWork(ctx, signal context.Context, tickMs int64, next func(context.Context, int64) error) error {
	waitCtx := ctx
	if signal != nil {
		waitCtx = signal
	}
	return next(waitCtx, tickMs)
}

// RunWorkLoop drives the task queue: claim queued work for idle agents and settle what they
// finish. It emits TASK events only: presence transitions belong to `startPresenceWatch`, and
// deriving them here too is what published every agent transition twice.
func RunWorkLoop(ctx context.Context, state *DaemonState, options types.WorkOptions, nextWake func(context.Context, int64) error) error {
	once := options.Once.Set && options.Once.Value
	continuous := options.Continuous.Set && options.Continuous.Value
	emit := workLoopEmitter(state, options)
	questionState := map[string]questionReaskState{}
	var lastSweepAt int64
	swept := false
	for !aborted(ctx, options) {
		db := storeOf(state)
		passStartedAt := state.Clock()
		install, err := options.Settings.Current()
		if err != nil {
			return err
		}
		nowMs := state.Clock().UnixMilli()
		lastSweepAt, swept = sweepRetentionIfDue(ctx, state, options, install, nowMs, lastSweepAt, swept)
		if err := reaskDueQuestions(ctx, db, install, questionState, nowMs, emit); err != nil {
			return err
		}
		pass, err := runOnePass(ctx, state, options, install, emit, once)
		if err != nil {
			return err
		}
		if once {
			return settleClaimedTasks(ctx, state, install, emit, options.Logger)
		}
		if stopWhenIdle(pass, continuous) {
			return nil
		}
		options.Logger.Trace("tick.work", orchlog.Int("idle", int64(pass.idle)), orchlog.Int("claimed", int64(pass.assigned)), orchlog.Int("open", int64(len(pass.tasks))), orchlog.Int("elapsedMs", state.Clock().Sub(passStartedAt).Milliseconds()))
		if err := waitForWork(ctx, options.Signal, options.TickMs(), nextWake); err != nil {
			return err
		}
	}
	return nil
}

// workLoopEmitter publishes a work event to the hook when one is set, and otherwise to every notifier.
func workLoopEmitter(state *DaemonState, options types.WorkOptions) emitter {
	orchDir := state.Directory
	return emitter(func(event orchd.NotifyEvent) error {
		if options.OnEvent != nil {
			options.OnEvent(event)
			return nil
		}
		current, err := options.Settings.Current()
		if err != nil {
			return err
		}
		emitAndNotify(state, func(types.NotifyEvent) {}, current.Notify, event, &orchDir, options.Settings, options.Logger)
		return nil
	})
}

// sweepRetentionIfDue sweeps expired rows when the retention interval has passed, and returns the sweep memory for the next pass.
func sweepRetentionIfDue(ctx context.Context, state *DaemonState, options types.WorkOptions, install types.GlobalSettings, nowMs, lastSweepAt int64, swept bool) (int64, bool) {
	interval := install.Retention.SweepIntervalMS
	if !interval.Set || (swept && nowMs-lastSweepAt < interval.Value) {
		return lastSweepAt, swept
	}
	counts := sweepExpiredRows(ctx, state.Directory, storeOf(state), state.Presence, state.Backends, sweepSettings{Retention: install.Retention}, time.UnixMilli(nowMs), options.Logger)
	if anySwept(counts) {
		options.Logger.Info("retention.swept", orchlog.Int("queue", counts.Queue), orchlog.Int("outbox", counts.Outbox), orchlog.Int("control_outcomes", counts.ControlOutcomes), orchlog.Int("events", counts.Events), orchlog.Int("runs", counts.Runs), orchlog.Int("ended_agents", counts.EndedAgents), orchlog.Int("logs", counts.Logs))
	}
	return nowMs, true
}

// reaskDueQuestions emits the asking event of every open question whose renag interval has passed.
func reaskDueQuestions(ctx context.Context, db *store.Store, install types.GlobalSettings, questionState map[string]questionReaskState, nowMs int64, emit emitter) error {
	pending, err := db.PendingQuestions(ctx)
	if err != nil {
		return err
	}
	var reaskErr error
	reaskQuestions(reaskQuestionsOptions{
		Questions:  pending,
		NowMs:      nowMs,
		IntervalMs: install.Questions.RenagMS,
		Limit:      install.Questions.RenagLimit,
		State:      questionState,
		Emit: func(question store.PendingQuestionRow, askCount int64, gaveUp bool) {
			if reaskErr != nil {
				return
			}
			event, err := reaskEvent(ctx, db, question, nowMs, askCount, gaveUp)
			if err != nil {
				reaskErr = err
				return
			}
			if event != nil {
				reaskErr = emit(*event)
			}
		},
	})
	return reaskErr
}

// workPass is what one pass of the work loop found and did.
type workPass struct {
	idle     int
	assigned int
	tasks    []orchd.Task
}

// runnerClaim is a task claimed for an idle runner, with the runner's presence entry.
type runnerClaim struct {
	entry   orchd.PresenceEntry
	claimed orchd.Task
}

// runOnePass settles finished work, claims queued tasks for idle agents, and pushes the claims to their agents.
func runOnePass(ctx context.Context, state *DaemonState, options types.WorkOptions, install types.GlobalSettings, emit emitter, once bool) (workPass, error) {
	db := storeOf(state)
	presenceByKey, err := state.Presence.LoadPresence(ctx)
	if err != nil {
		return entities.ErrorValue[workPass](err)
	}
	if err := settleClaimedTasks(ctx, state, install, emit, options.Logger); err != nil {
		return workPass{}, err
	}
	tasks, err := queue.ListTasks(ctx, db, state.Clock())
	if err != nil {
		return workPass{}, err
	}
	idle, err := idleRunnersFor(ctx, db, presenceByKey, tasks)
	if err != nil {
		return workPass{}, err
	}
	claims, err := claimIdleRunners(ctx, state, options, install, tasks, idle, emit, once)
	if err != nil {
		return workPass{}, err
	}
	if err := assignClaimedTasks(ctx, state, options, claims, emit); err != nil {
		return workPass{}, err
	}
	return workPass{idle: len(idle), assigned: len(claims), tasks: tasks}, nil
}

// idleRunnersFor is the idle runners that hold no claimed task, in the order of their presence keys.
func idleRunnersFor(ctx context.Context, db *store.Store, presenceByKey map[string]orchd.PresenceEntry, tasks []orchd.Task) ([]idleRunner, error) {
	// An agent holding a claimed task has it, even before its first report: it takes no other.
	holding := map[string]bool{}
	for _, task := range tasks {
		if task.State == orchd.TaskStateClaimed {
			if attempt := currentAttempt(task); attempt != nil {
				holding[attempt.AgentId] = true
			}
		}
	}
	idle := []idleRunner{}
	for _, entry := range sortedPresence(presenceByKey) {
		if !agentIdle(entry) {
			continue
		}
		runner, err := runnerOf(ctx, db, entry)
		if err != nil {
			return nil, err
		}
		if runner != nil && !holding[string(runner.agentID)] {
			idle = append(idle, *runner)
		}
	}
	return idle, nil
}

// claimIdleRunners claims the next queued task for each idle runner, and emits each claim.
func claimIdleRunners(ctx context.Context, state *DaemonState, options types.WorkOptions, install types.GlobalSettings, tasks []orchd.Task, idle []idleRunner, emit emitter, once bool) ([]runnerClaim, error) {
	db := storeOf(state)
	claims := []runnerClaim{}
	for _, runner := range idle {
		// The facade resolves agent/pack/space eligibility from the registered
		// agent id and open pack intake. A foreign pack never sees this task.
		task, err := queue.NextQueuedTask(ctx, db, state.Clock(), runner.agentID, int(install.Queue.MaxRetries), tasks)
		if err != nil {
			return nil, err
		}
		dispatchID := types.DispatchId(util.RandomUUID())
		if task == nil {
			continue
		}
		taken, err := queue.ClaimTask(ctx, db, state.Clock(), task.Id, runner.agentID, dispatchID)
		if err != nil {
			return nil, err
		}
		if !taken {
			continue
		}
		claimed, err := queue.RequireTask(ctx, db, state.Clock(), task.Id)
		if err != nil {
			return nil, err
		}
		if err := emitTaskEvent(ctx, state.Here, db, runner.entry, claimed, task.State, orchd.Optional[string]{}, emit); err != nil {
			return nil, err
		}
		claims = append(claims, runnerClaim{entry: runner.entry, claimed: claimed})
		if once || aborted(ctx, options) {
			break
		}
	}
	return claims, nil
}

// assignClaimedTasks pushes each claimed task to its agent, up to the configured dispatch concurrency.
func assignClaimedTasks(ctx context.Context, state *DaemonState, options types.WorkOptions, claims []runnerClaim, emit emitter) error {
	current, err := options.Settings.Current()
	if err != nil {
		return err
	}
	_, err = util.MapWithLimit(ctx.Done(), claims, int(current.Queue.DispatchConcurrency), func(item runnerClaim) (struct{}, error) {
		return struct{}{}, assignTask(ctx, state, options, item.entry, item.claimed, emit)
	})
	return err
}

// hasClaimedTask is true when any task is claimed.
func hasClaimedTask(tasks []orchd.Task) bool {
	return slices.ContainsFunc(tasks, func(task orchd.Task) bool { return task.State == orchd.TaskStateClaimed })
}

// stopWhenIdle is true when a pass assigned nothing, no task is claimed, and the loop is not continuous.
func stopWhenIdle(pass workPass, continuous bool) bool {
	return pass.assigned == 0 && !hasClaimedTask(pass.tasks) && !continuous
}
