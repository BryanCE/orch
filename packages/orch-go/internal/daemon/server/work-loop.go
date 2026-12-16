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
	agentID string
}

// runnerOf is the agent behind an idle process, or nil when orch has no live row for it. A
// process with no row belongs to no pack, so no scope reaches it and no queued task may go to it.
func runnerOf(ctx context.Context, db *store.Store, entry orchd.PresenceEntry) (*idleRunner, error) {
	if !shared.IsAgentId(entry.Key) {
		return nil, nil
	}
	view, err := db.AgentView(ctx, entry.Key)
	if err != nil {
		return nil, err
	}
	if view == nil || view.EndedAt.Set {
		return nil, nil
	}
	return &idleRunner{entry: entry, agentID: entry.Key}, nil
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
			runners[runner.agentID] = *runner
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

// StatusStamp is what an agent's reported status says about the dispatch it answers.
type StatusStamp struct {
	DispatchId orchd.Optional[string]
	UpdatedAt  orchd.Optional[float64]
}

func stampOf(entry orchd.PresenceEntry) *StatusStamp {
	if entry.Status == nil {
		return nil
	}
	updatedAt := entry.Status.UpdatedAt
	return &StatusStamp{DispatchId: entry.Status.DispatchId, UpdatedAt: orchd.Some(updatedAt)}
}

// StatusSpeaksForTask is true when the agent's reported status speaks for THIS task's dispatch:
// the ids match, or the bridge reports none at all (hook-based harnesses cannot attribute one). A
// status carrying a DIFFERENT id is another prompt's, an orchestrator's own dispatch, say, and
// settling from it is how results crossed wires.
func StatusSpeaksForTask(status *StatusStamp, task orchd.Task) bool {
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
	return attempt != nil && status.DispatchId.Value == attempt.DispatchId
}

func buildTaskHeader(ctx context.Context, state *DaemonState, view *orchd.AgentView, options types.WorkOptions, runnerID *string) (string, error) {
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
	return workerprompt.WorkerHeaderFor(os.Getenv, extension, headerContext), nil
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
func applyWorkerRules(ctx context.Context, state *DaemonState, options types.WorkOptions, runnerID *string, headerContext *types.WorkerHeaderContext) error {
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
	role, err := db.AgentExtension(ctx, view.Id, *adapter)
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
func applyStoredReadOnly(ctx context.Context, db *store.Store, runnerID string, headerContext *types.WorkerHeaderContext) error {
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
	dispatchID string
	log        types.Logger
}

func prepareTaskDispatch(ctx context.Context, state *DaemonState, options types.WorkOptions, entry orchd.PresenceEntry, task orchd.Task) (taskDispatch, error) {
	// The key is the identity; everything else about the agent is COMPOSED from
	// the tables that own each fact, never decoded out of the address.
	var runnerID *string
	if attempt := currentAttempt(task); attempt != nil {
		runnerID = &attempt.AgentId
	} else if shared.IsAgentId(entry.Key) {
		runnerID = &entry.Key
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
	var dispatchID string
	if attempt := currentAttempt(task); attempt != nil {
		dispatchID = attempt.DispatchId
	} else {
		dispatchID = util.RandomUUID()
	}
	correlated := options.Logger.ForCorrelation(dispatchID)
	log := correlated
	if runnerID != nil {
		log = correlated.ForAgent(*runnerID)
	}
	return taskDispatch{prompt: prompt, dispatchID: dispatchID, log: log}, nil
}

// reportTaskDelivery says where the task's prompt went: the agent's outbox or its input. Its status reports say the rest.
func reportTaskDelivery(ctx context.Context, state *DaemonState, options types.WorkOptions, entry orchd.PresenceEntry, task orchd.Task, ack types.DeliveryAck) error {
	view, err := storeOf(state).AgentView(ctx, entry.Key)
	if err != nil {
		return err
	}
	var name orchd.Optional[string]
	if view != nil {
		name = orchd.Some(view.Name)
	}
	return shared.WriteDelivery(os.Stdout, shared.Delivery{
		Target: entry.Key,
		Name:   shared.DisplayName(name, entry.Key),
		Action: shared.DeliveryAction("task"),
		ID:     task.Id,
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
	ack, err := options.Deliver(entry.Key, prepared.prompt, prepared.dispatchID)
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
func emitTaskEvent(ctx context.Context, db *store.Store, entry orchd.PresenceEntry, task orchd.Task, oldState orchd.TaskState, lastError orchd.Optional[string], emit emitter) error {
	event, err := taskEvent(ctx, db, entry, task, oldState, task.State, lastError)
	if err != nil {
		return err
	}
	return emit(event)
}

func taskEvent(ctx context.Context, db *store.Store, entry orchd.PresenceEntry, task orchd.Task, oldState, newState orchd.TaskState, lastError orchd.Optional[string]) (orchd.NotifyEvent, error) {
	view, err := db.AgentView(ctx, entry.Key)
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
	host, err := EventHost(ctx, db, task.EnqueuedBy)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	if host == nil {
		own, err := hosts.HostIdentity()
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
		if task.State != orchd.TaskStateClaimed {
			continue
		}
		attempt := currentAttempt(task)
		if attempt == nil {
			continue
		}
		runner, held := runners[attempt.AgentId]
		// Failure closes this attempt. Scope, not the former runner, decides where
		// a retry may land; pack work therefore survives one member disappearing.
		if !held || runner.entry.Liveness == "dead" {
			settled, err := queue.RecordTaskFailure(ctx, db, state.Clock(), task.Id, fmt.Sprintf("claiming agent %s is gone", attempt.AgentId))
			if err != nil {
				return err
			}
			if held {
				if err := emitTaskEvent(ctx, db, runner.entry, settled, task.State, attempt.Error, emit); err != nil {
					return err
				}
			}
			continue
		}
		agent := runner.entry
		status := agent.Status
		if !StatusSpeaksForTask(stampOf(agent), task) {
			continue
		}
		if status != nil && orchd.AgentState(status.State) == orchd.AgentStateDone {
			var result json.RawMessage
			if agent.Result.Set {
				encoded, err := json.Marshal(agent.Result.Value)
				if err != nil {
					return err
				}
				result = encoded
			}
			settled, err := settleAndReport(ctx, state.Wake, db, install, task.Id, logger, state.Clock, func() (orchd.Task, error) {
				return queue.RecordTaskDone(ctx, db, state.Clock(), task.Id, result)
			})
			if err != nil {
				return err
			}
			if err := emitTaskEvent(ctx, db, agent, settled, task.State, orchd.Optional[string]{}, emit); err != nil {
				return err
			}
		}
		if status != nil && orchd.AgentState(status.State) == orchd.AgentStateError {
			failure := "agent reported error"
			if status.LastError.Set {
				failure = status.LastError.Value
			}
			if err := settleError(ctx, state, install, task, failure, agent, emit, logger); err != nil {
				return err
			}
		}
	}
	return nil
}

// questionReaskState is what the loop remembers about one open question it asked again.
type questionReaskState struct {
	LastAskedAt int64
	AskCount    int64
	GaveUp      bool
}

// reaskQuestionsOptions are the open questions, the clock, the policy and the memory ReaskQuestions decides with.
type reaskQuestionsOptions struct {
	Questions  []store.PendingQuestionRow
	NowMs      int64
	IntervalMs int64
	Limit      int64
	State      map[string]questionReaskState
	Emit       func(question store.PendingQuestionRow, askCount int64, gaveUp bool)
}

// ReaskQuestions decides which open questions need another asking event. The store and clock are
// injected so this policy remains deterministic and does not sleep in its tests.
func ReaskQuestions(options reaskQuestionsOptions) {
	pending := map[string]bool{}
	for _, question := range options.Questions {
		pending[question.ID] = true
	}
	for id := range options.State {
		if !pending[id] {
			delete(options.State, id)
		}
	}
	for _, question := range options.Questions {
		current, known := options.State[question.ID]
		if !known {
			current = questionReaskState{LastAskedAt: question.AskedAt, AskCount: 1, GaveUp: false}
		}
		options.State[question.ID] = current
		if current.GaveUp || options.NowMs-current.LastAskedAt < options.IntervalMs {
			continue
		}
		askCount := min(current.AskCount+1, options.Limit)
		gaveUp := askCount >= options.Limit
		options.State[question.ID] = questionReaskState{LastAskedAt: options.NowMs, AskCount: askCount, GaveUp: gaveUp}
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
	asking, err := event.AsAsking()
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

func settleAndReport(ctx context.Context, wake *WakeSignal, db *store.Store, install types.GlobalSettings, taskID string, logger types.Logger, clock func() time.Time, record func() (orchd.Task, error)) (orchd.Task, error) {
	settled, err := record()
	if err != nil {
		return orchd.Task{}, err
	}
	if err := DeliverTaskResult(ctx, wake, db, &install, taskID, clock(), logger); err != nil {
		return orchd.Task{}, err
	}
	return settled, nil
}

func settleError(ctx context.Context, state *DaemonState, install types.GlobalSettings, task orchd.Task, failure string, entry orchd.PresenceEntry, emit emitter, logger types.Logger) error {
	db := storeOf(state)
	settled, err := settleAndReport(ctx, state.Wake, db, install, task.Id, logger, state.Clock, func() (orchd.Task, error) {
		return queue.RecordTaskFailure(ctx, db, state.Clock(), task.Id, failure)
	})
	if err != nil {
		return err
	}
	return emitTaskEvent(ctx, db, entry, settled, task.State, orchd.Some(failure), emit)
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
	orchDir := state.Directory
	once := options.Once.Set && options.Once.Value
	continuous := options.Continuous.Set && options.Continuous.Value
	emit := emitter(func(event orchd.NotifyEvent) error {
		if options.OnEvent != nil {
			options.OnEvent(event)
			return nil
		}
		current, err := options.Settings.Current()
		if err != nil {
			return err
		}
		EmitAndNotify(state, func(types.NotifyEvent) {}, current.Notify, event, &orchDir, options.Settings, options.Logger)
		return nil
	})
	questionState := map[string]questionReaskState{}
	var lastSweepAt int64
	swept := false
	for !aborted(ctx, options) {
		db := storeOf(state)
		passStartedAt := time.Now()
		install, err := options.Settings.Current()
		if err != nil {
			return err
		}
		nowMs := state.Clock().UnixMilli()
		if interval := install.Retention.SweepIntervalMS; interval.Set && (!swept || nowMs-lastSweepAt >= interval.Value) {
			lastSweepAt = nowMs
			swept = true
			counts := SweepExpiredRows(ctx, orchDir, db, state.Presence, state.Backends, SweepSettings{Retention: install.Retention}, time.UnixMilli(nowMs), options.Logger)
			if anySwept(counts) {
				options.Logger.Info("retention.swept", orchlog.Int("queue", counts.Queue), orchlog.Int("outbox", counts.Outbox), orchlog.Int("control_outcomes", counts.ControlOutcomes), orchlog.Int("events", counts.Events), orchlog.Int("runs", counts.Runs), orchlog.Int("ended_agents", counts.EndedAgents), orchlog.Int("logs", counts.Logs))
			}
		}
		pending, err := db.PendingQuestions(ctx)
		if err != nil {
			return err
		}
		var reaskErr error
		ReaskQuestions(reaskQuestionsOptions{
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
		if reaskErr != nil {
			return reaskErr
		}
		maxRetries := install.Queue.MaxRetries
		presenceByKey, err := state.Presence.LoadPresence(ctx)
		if err != nil {
			return err
		}
		if err := settleClaimedTasks(ctx, state, install, emit, options.Logger); err != nil {
			return err
		}
		tasks, err := queue.ListTasks(ctx, db, state.Clock())
		if err != nil {
			return err
		}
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
				return err
			}
			if runner != nil && !holding[runner.agentID] {
				idle = append(idle, *runner)
			}
		}
		type claim struct {
			entry   orchd.PresenceEntry
			claimed orchd.Task
		}
		claims := []claim{}
		for _, runner := range idle {
			// The facade resolves agent/pack/space eligibility from the registered
			// agent id and open pack intake. A foreign pack never sees this task.
			task, err := queue.NextQueuedTask(ctx, db, state.Clock(), runner.agentID, int(maxRetries), tasks)
			if err != nil {
				return err
			}
			dispatchID := util.RandomUUID()
			if task == nil {
				continue
			}
			taken, err := queue.ClaimTask(ctx, db, state.Clock(), task.Id, runner.agentID, dispatchID)
			if err != nil {
				return err
			}
			if !taken {
				continue
			}
			claimed, err := queue.RequireTask(ctx, db, state.Clock(), task.Id)
			if err != nil {
				return err
			}
			if err := emitTaskEvent(ctx, db, runner.entry, claimed, task.State, orchd.Optional[string]{}, emit); err != nil {
				return err
			}
			claims = append(claims, claim{entry: runner.entry, claimed: claimed})
			if once || aborted(ctx, options) {
				break
			}
		}
		current, err := options.Settings.Current()
		if err != nil {
			return err
		}
		if _, err := util.MapWithLimit(ctx.Done(), claims, int(current.Queue.DispatchConcurrency), func(item claim) (struct{}, error) {
			return struct{}{}, assignTask(ctx, state, options, item.entry, item.claimed, emit)
		}); err != nil {
			return err
		}
		assigned := len(claims)
		if once {
			return settleClaimedTasks(ctx, state, install, emit, options.Logger)
		}
		claimed := false
		for _, task := range tasks {
			if task.State == orchd.TaskStateClaimed {
				claimed = true
				break
			}
		}
		if assigned == 0 && !claimed && !continuous {
			return nil
		}
		options.Logger.Trace("tick.work", orchlog.Int("idle", int64(len(idle))), orchlog.Int("claimed", int64(assigned)), orchlog.Int("open", int64(len(tasks))), orchlog.Int("elapsedMs", time.Since(passStartedAt).Milliseconds()))
		if err := waitForWork(ctx, options.Signal, options.TickMs(), nextWake); err != nil {
			return err
		}
	}
	return nil
}
