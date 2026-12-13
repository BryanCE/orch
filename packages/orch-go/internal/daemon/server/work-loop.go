package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// RandomUUID is a random version 4 UUID.
func RandomUUID() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	data[6] = data[6]&0x0f | 0x40
	data[8] = data[8]&0x3f | 0x80
	encoded := hex.EncodeToString(data[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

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
	if view == nil || view.EndedAt != nil {
		return nil, nil
	}
	return &idleRunner{entry: entry, agentID: entry.Key}, nil
}

// sortedPresence is every presence entry, in the order of their keys.
func sortedPresence(presenceByKey map[string]orchd.PresenceEntry) []orchd.PresenceEntry {
	keys := make([]string, 0, len(presenceByKey))
	for key := range presenceByKey {
		keys = append(keys, key)
	}
	sort.Strings(keys)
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
	DispatchId *string
	UpdatedAt  *float64
}

func stampOf(entry orchd.PresenceEntry) *StatusStamp {
	if entry.Status == nil {
		return nil
	}
	updatedAt := entry.Status.UpdatedAt
	return &StatusStamp{DispatchId: entry.Status.DispatchId, UpdatedAt: &updatedAt}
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
	if attempt != nil && status.UpdatedAt != nil && *status.UpdatedAt < attempt.Since {
		return false
	}
	if status.DispatchId == nil {
		return true
	}
	return attempt != nil && *status.DispatchId == attempt.DispatchId
}

// jsonObject is a value as the JSON object its fields make.
func jsonObject(value any) (map[string]json.RawMessage, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	object := map[string]json.RawMessage{}
	if string(encoded) == "null" {
		return object, nil
	}
	if err := json.Unmarshal(encoded, &object); err != nil {
		return nil, err
	}
	return object, nil
}

// mergedHeaderContext is the header context the objects make, a later object's field over an earlier one's.
func mergedHeaderContext(parts ...any) (types.WorkerHeaderContext, error) {
	merged := map[string]json.RawMessage{}
	for _, part := range parts {
		object, err := jsonObject(part)
		if err != nil {
			return types.WorkerHeaderContext{}, err
		}
		for key, value := range object {
			merged[key] = value
		}
	}
	encoded, err := json.Marshal(merged)
	if err != nil {
		return types.WorkerHeaderContext{}, err
	}
	var header types.WorkerHeaderContext
	if err := json.Unmarshal(encoded, &header); err != nil {
		return types.WorkerHeaderContext{}, err
	}
	return header, nil
}

func buildTaskHeader(ctx context.Context, state *DaemonState, view *orchd.AgentView, options types.WorkOptions, runnerID *string) (string, error) {
	db := storeOf(state)
	// The daemon is not this agent's spawner; provenance names it. Only a spawner
	// still writing live presence can receive the reply the clause instructs, and
	// a presence key is that spawner's minted id.
	spawnerRepliable := false
	if view != nil && view.SpawnedBy != nil {
		live, err := processplace.RecordedProcessIsLive(ctx, db, *view.SpawnedBy, nil)
		if err != nil {
			return "", err
		}
		spawnerRepliable = live
	}
	var directory *string
	if runnerID != nil {
		found, err := AgentProjectDirectory(ctx, state, *runnerID)
		if err != nil {
			return "", err
		}
		directory = found
	}
	project, err := options.SettingsFor(directory)
	if err != nil {
		return "", err
	}
	valid, err := settings.ValidProjectSettings(project)
	if err != nil {
		return "", err
	}
	rules := workerprompt.WorkerRules(valid)
	var extension *types.ExtensionRole
	if view != nil && view.HarnessId != "" {
		packageRoot, err := daemonPackageRoot()
		if err != nil {
			return "", err
		}
		if adapter, found := adapters.GetAdapter(view.HarnessId, packageRoot, db); found {
			role, err := db.AgentExtension(ctx, view.Id, *adapter)
			if err != nil {
				return "", err
			}
			extension = &role
		}
	}
	var place *authority.WorkerPlace
	if view != nil {
		encoded, err := json.Marshal(view)
		if err != nil {
			return "", err
		}
		var found authority.WorkerPlace
		if err := json.Unmarshal(encoded, &found); err != nil {
			return "", err
		}
		place = &found
	}
	var stored any
	if runnerID != nil {
		header, err := StoredHeaderContext(ctx, state.Directory, *runnerID, db)
		if err != nil {
			return "", err
		}
		stored = header
	}
	headerContext, err := mergedHeaderContext(map[string]any{"spawnerRepliable": spawnerRepliable}, workerprompt.WorkerPlaceContext(place), rules, stored)
	if err != nil {
		return "", err
	}
	return workerprompt.WorkerHeaderFor(os.Getenv, extension, headerContext), nil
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
		dispatchID, err = RandomUUID()
		if err != nil {
			return taskDispatch{}, err
		}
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
	var name *string
	if view != nil {
		name = &view.Name
	}
	return commands.WriteDelivery(commands.Delivery{
		Target: entry.Key,
		Name:   commands.DisplayName(name, entry.Key),
		Action: commands.DeliveryAction("task"),
		ID:     task.Id,
		Ack:    ack,
	}, commands.DeliveryOptions{JSON: options.JSON != nil && *options.JSON, Suffix: nil})
}

// dispatchTask sends a task's prompt to its agent once, through its outbox. A delivery that fails
// returns to the caller, which settles the task.
func dispatchTask(ctx context.Context, state *DaemonState, options types.WorkOptions, entry orchd.PresenceEntry, task orchd.Task) error {
	prepared, err := prepareTaskDispatch(ctx, state, options, entry, task)
	if err != nil {
		return err
	}
	prepared.log.Info("dispatch.delivering", map[string]types.LogValue{"target": logString(entry.Key), "handle": logString(entry.Key)}, nil)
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

func taskEvent(ctx context.Context, db *store.Store, entry orchd.PresenceEntry, task orchd.Task, oldState, newState orchd.TaskState, lastError *string) (orchd.NotifyEvent, error) {
	view, err := db.AgentView(ctx, entry.Key)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	space := task.ScopeSpaceId
	var name *string
	if view != nil {
		name = &view.Name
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
	spaceLabel := "space"
	if space != nil {
		spaceLabel = *space
	}
	agent := notify.AbstractAgentLabel(spaceLabel, entry.Key)
	if name != nil {
		agent = *name
	}
	// Cq4: the lifecycle/result event belongs to the enqueuer, not the runner.
	return makeNotifyEvent(struct {
		Type      string             `json:"type"`
		Key       string             `json:"key"`
		Host      orchd.HostIdentity `json:"host"`
		Space     *string            `json:"space,omitempty"`
		Agent     *string            `json:"agent"`
		Name      *string            `json:"name"`
		Tab       *string            `json:"tab"`
		Model     *string            `json:"model"`
		OldState  orchd.TaskState    `json:"oldState"`
		NewState  orchd.TaskState    `json:"newState"`
		Task      string             `json:"task"`
		Ts        string             `json:"ts"`
		LastError *string            `json:"lastError,omitempty"`
	}{
		Type:      "task",
		Key:       task.EnqueuedBy,
		Host:      *host,
		Space:     space,
		Agent:     &agent,
		Name:      name,
		Tab:       nil,
		Model:     nil,
		OldState:  oldState,
		NewState:  newState,
		Task:      task.Text,
		Ts:        taskTimestamp(task.UpdatedAt),
		LastError: lastError,
	})
}

func settleClaimedTasks(ctx context.Context, state *DaemonState, install types.InstallSettings, emit emitter, logger types.Logger) error {
	db := storeOf(state)
	presenceByKey, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return err
	}
	runners, err := runnersByAgent(ctx, db, presenceByKey)
	if err != nil {
		return err
	}
	tasks, err := queue.ListTasks(ctx, db)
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
			settled, err := queue.RecordTaskFailure(ctx, db, task.Id, fmt.Sprintf("claiming agent %s is gone", attempt.AgentId))
			if err != nil {
				return err
			}
			if held {
				event, err := taskEvent(ctx, db, runner.entry, settled, task.State, settled.State, attempt.Error)
				if err != nil {
					return err
				}
				if err := emit(event); err != nil {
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
			if agent.Result != nil {
				encoded, err := json.Marshal(*agent.Result)
				if err != nil {
					return err
				}
				result = encoded
			}
			settled, err := queue.RecordTaskDone(ctx, db, task.Id, result)
			if err != nil {
				return err
			}
			if err := DeliverTaskResult(ctx, db, &install, task.Id, logger); err != nil {
				return err
			}
			event, err := taskEvent(ctx, db, agent, settled, task.State, settled.State, nil)
			if err != nil {
				return err
			}
			if err := emit(event); err != nil {
				return err
			}
		}
		if status != nil && orchd.AgentState(status.State) == orchd.AgentStateError {
			failure := "agent reported error"
			if status.LastError != nil {
				failure = *status.LastError
			}
			if err := settleError(ctx, state, install, task, failure, agent, emit, logger); err != nil {
				return err
			}
		}
	}
	return nil
}

// QuestionReaskState is what the loop remembers about one open question it asked again.
type QuestionReaskState struct {
	LastAskedAt int64
	AskCount    int64
	GaveUp      bool
}

// ReaskQuestionsOptions are the open questions, the clock, the policy and the memory ReaskQuestions decides with.
type ReaskQuestionsOptions struct {
	Questions  []store.PendingQuestionRow
	NowMs      int64
	IntervalMs int64
	Limit      int64
	State      map[string]QuestionReaskState
	Emit       func(question store.PendingQuestionRow, askCount int64, gaveUp bool)
}

// ReaskQuestions decides which open questions need another asking event. The store and clock are
// injected so this policy remains deterministic and does not sleep in its tests.
func ReaskQuestions(options ReaskQuestionsOptions) {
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
			current = QuestionReaskState{LastAskedAt: question.AskedAt, AskCount: 1, GaveUp: false}
		}
		options.State[question.ID] = current
		if current.GaveUp || options.NowMs-current.LastAskedAt < options.IntervalMs {
			continue
		}
		askCount := min(current.AskCount+1, options.Limit)
		gaveUp := askCount >= options.Limit
		options.State[question.ID] = QuestionReaskState{LastAskedAt: options.NowMs, AskCount: askCount, GaveUp: gaveUp}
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
	event, err := AskingEventFromRow(ctx, db, *status, orchd.AgentStateAsking, askCount, gaveUp, time.UnixMilli(nowMs))
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, err
	}
	task, err := json.Marshal("Q: " + question.Question)
	if err != nil {
		return nil, err
	}
	fields["task"] = task
	asked, err := makeNotifyEvent(fields)
	if err != nil {
		return nil, err
	}
	return &asked, nil
}

func settleError(ctx context.Context, state *DaemonState, install types.InstallSettings, task orchd.Task, failure string, entry orchd.PresenceEntry, emit emitter, logger types.Logger) error {
	db := storeOf(state)
	// A failed attempt remains derived as failed until the next attempt INSERT.
	// Selection policy below enforces max_retries + 1 total attempts.
	settled, err := queue.RecordTaskFailure(ctx, db, task.Id, failure)
	if err != nil {
		return err
	}
	// Cq4: a failure reports back too — silence is the worst outcome for the
	// orch that asked, and it may be in another pack with nothing else to read.
	if err := DeliverTaskResult(ctx, db, &install, task.Id, logger); err != nil {
		return err
	}
	event, err := taskEvent(ctx, db, entry, settled, task.State, settled.State, &failure)
	if err != nil {
		return err
	}
	return emit(event)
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
	current, err := queue.RequireTask(ctx, db, task.Id)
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

// RunWorkLoop drives the task queue: claim queued work for idle agents and settle what they
// finish. It emits TASK events only: presence transitions belong to `startPresenceWatch`, and
// deriving them here too is what published every agent transition twice.
func RunWorkLoop(ctx context.Context, state *DaemonState, options types.WorkOptions) error {
	orchDir := state.Directory
	once := options.Once != nil && *options.Once
	continuous := options.Continuous != nil && *options.Continuous
	emit := emitter(func(event orchd.NotifyEvent) error {
		if options.OnEvent != nil {
			options.OnEvent(event)
			return nil
		}
		current, err := options.Settings.Current()
		if err != nil {
			return err
		}
		EmitAndNotify(func(types.NotifyEvent) {}, current.Notify, event, &orchDir, options.Settings, options.Logger)
		return nil
	})
	questionState := map[string]QuestionReaskState{}
	var lastSweepAt int64
	swept := false
	for !aborted(ctx, options) {
		db := storeOf(state)
		passStartedAt := time.Now()
		install, err := options.Settings.Current()
		if err != nil {
			return err
		}
		nowMs := time.Now().UnixMilli()
		if interval := install.Retention.SweepIntervalMS; interval != nil && (!swept || nowMs-lastSweepAt >= *interval) {
			lastSweepAt = nowMs
			swept = true
			counts := SweepExpiredRows(ctx, orchDir, db, SweepSettings{Retention: install.Retention}, time.UnixMilli(nowMs), options.Logger)
			if anySwept(counts) {
				options.Logger.Info("retention.swept", map[string]types.LogValue{
					"queue":            logInt(counts.Queue),
					"outbox":           logInt(counts.Outbox),
					"control_outcomes": logInt(counts.ControlOutcomes),
					"events":           logInt(counts.Events),
					"runs":             logInt(counts.Runs),
					"ended_agents":     logInt(counts.EndedAgents),
					"logs":             logInt(counts.Logs),
				}, nil)
			}
		}
		pending, err := db.PendingQuestions(ctx)
		if err != nil {
			return err
		}
		var reaskErr error
		ReaskQuestions(ReaskQuestionsOptions{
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
		presenceByKey, err := presence.LoadPresence(ctx, db)
		if err != nil {
			return err
		}
		if err := settleClaimedTasks(ctx, state, install, emit, options.Logger); err != nil {
			return err
		}
		tasks, err := queue.ListTasks(ctx, db)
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
			task, err := queue.NextQueuedTask(ctx, db, runner.agentID, int(maxRetries), tasks)
			if err != nil {
				return err
			}
			dispatchID, err := RandomUUID()
			if err != nil {
				return err
			}
			if task == nil {
				continue
			}
			taken, err := queue.ClaimTask(ctx, db, task.Id, runner.agentID, dispatchID)
			if err != nil {
				return err
			}
			if !taken {
				continue
			}
			claimed, err := queue.RequireTask(ctx, db, task.Id)
			if err != nil {
				return err
			}
			event, err := taskEvent(ctx, db, runner.entry, claimed, task.State, claimed.State, nil)
			if err != nil {
				return err
			}
			if err := emit(event); err != nil {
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
		options.Logger.Trace("tick.work", map[string]types.LogValue{
			"idle":      logInt(int64(len(idle))),
			"claimed":   logInt(int64(assigned)),
			"open":      logInt(int64(len(tasks))),
			"elapsedMs": logInt(time.Since(passStartedAt).Milliseconds()),
		}, nil)
		waitCtx := ctx
		if options.Signal != nil {
			waitCtx = options.Signal
		}
		if err := options.Wake.Next(waitCtx, options.TickMs); err != nil {
			return err
		}
	}
	return nil
}
