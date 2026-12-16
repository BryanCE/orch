package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CancelTask cancels a task when the caller is permitted to do so.
func CancelTask(ctx context.Context, s *store.Store, now time.Time, id, cancelledBy string, human ...bool) (orchd.Task, error) {
	task, err := RequireTask(ctx, s, now, id)
	if err != nil {
		return orchd.Task{}, err
	}
	targeted, err := s.AgentsInTaskScope(ctx, types.TaskId(id))
	if err != nil {
		return orchd.Task{}, err
	}
	permitted := len(human) > 0 && human[0] || task.EnqueuedBy == cancelledBy
	if !permitted {
		for _, agentID := range targeted {
			holds, err := s.HoldsLease(ctx, types.AgentId(agentID), cancelledBy)
			if err != nil {
				return orchd.Task{}, err
			}
			if holds {
				permitted = true
				break
			}
		}
	}
	if !permitted {
		task.Error = "Cancellation is not permitted for this caller"
		return task, nil
	}
	if task.State == orchd.TaskStateCancelled {
		return task, nil
	}
	if err := s.InsertCancellation(ctx, types.TaskId(id), cancelledBy, now.UnixMilli()); err != nil {
		return orchd.Task{}, err
	}
	return RequireTask(ctx, s, now, id)
}

// EditTask changes task text and options before its first claim.
func EditTask(ctx context.Context, s *store.Store, now time.Time, id, editedBy string, changes store.TaskChanges) (orchd.Task, error) {
	task, err := RequireTask(ctx, s, now, id)
	if err != nil {
		return orchd.Task{}, err
	}
	if err := s.UpdateTask(ctx, types.TaskId(id), types.AgentId(editedBy), changes); err != nil {
		task.Error = err.Error()
		return task, nil
	}
	return RequireTask(ctx, s, now, id)
}

// TakeOnTask takes an orphaned task onto the taker's existing pack.
func TakeOnTask(ctx context.Context, s *store.Store, now time.Time, id string, takerID types.AgentId) (orchd.Task, error) {
	taker, err := s.AgentByID(ctx, takerID)
	if err != nil {
		return orchd.Task{}, err
	}
	if taker == nil || taker.Ending != nil {
		return orchd.Task{}, fmt.Errorf("Unknown live task taker: %s", takerID)
	}
	if err := s.RescopeTask(ctx, types.TaskId(id), types.PackId(taker.RootAgentID)); err != nil {
		return orchd.Task{}, err
	}
	return RequireTask(ctx, s, now, id)
}

// Reap explicitly removes an unrunnable task.
func ReapTask(ctx context.Context, s *store.Store, id string, _ ...string) (bool, error) {
	return s.DeleteUnrunnableTask(ctx, types.TaskId(id))
}

func agentMayClaim(task orchd.Task, agentID types.AgentId) bool {
	return (task.ScopeAgentId.Set && task.ScopeAgentId.Value == string(agentID)) || task.ScopePackId.Set || task.ScopeSpaceId.Set
}

func fitsAgent(ctx context.Context, s *store.Store, task orchd.Task, agentID types.AgentId) (bool, error) {
	laneOK, err := checkAgentLane(ctx, s, task, agentID)
	if err != nil || !laneOK {
		return false, err
	}
	agent, err := s.AgentByID(ctx, agentID)
	if err != nil {
		return false, err
	}
	if task.Opts.Harness != "" && (agent == nil || agent.HarnessID != types.AdapterId(task.Opts.Harness)) {
		return false, nil
	}
	return checkAgentModel(ctx, s, task, agentID)
}

// checkAgentLane reports whether the agent's lane matches the task's lane option.
func checkAgentLane(ctx context.Context, s *store.Store, task orchd.Task, agentID types.AgentId) (bool, error) {
	lane, err := s.LaneOf(ctx, agentID)
	if err != nil {
		return false, err
	}
	if task.Opts.Lane != "" && task.Opts.Lane != valueOrEmpty(lane) || task.Opts.Lane == "" && lane != nil {
		return false, nil
	}
	return true, nil
}

// checkAgentModel reports whether the agent's current tuning matches the task's model option.
func checkAgentModel(ctx context.Context, s *store.Store, task orchd.Task, agentID types.AgentId) (bool, error) {
	if task.Opts.Model == "" {
		return true, nil
	}
	tuning, err := s.CurrentTuning(ctx, agentID)
	if err != nil {
		return false, err
	}
	return tuning != nil && settings.MatchesModelPattern([]string{task.Opts.Model}, tuning.Model), nil
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ClaimTask records an attempt when an agent can claim the task.
func ClaimTask(ctx context.Context, s *store.Store, now time.Time, id string, agentID types.AgentId, dispatchID types.DispatchId) (bool, error) {
	agent := agentID
	task, err := RequireTask(ctx, s, now, id)
	if err != nil {
		return false, err
	}
	if task.State != orchd.TaskStateQueued && task.State != orchd.TaskStateFailed || !agentMayClaim(task, agent) {
		return false, nil
	}
	fits, err := fitsAgent(ctx, s, task, agent)
	if err != nil || !fits {
		return false, err
	}
	eligible, err := checkClaimScope(ctx, s, task, agent, types.TaskId(id))
	if err != nil || !eligible {
		return false, err
	}
	since := pickAttemptSince(now, task)
	if err := s.InsertAttempt(ctx, types.TaskId(id), agentID, dispatchID, since); err != nil {
		if isOpenAttemptConflict(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// checkClaimScope reports whether the agent may claim task id, where a failed task also counts its scope.
func checkClaimScope(ctx context.Context, s *store.Store, task orchd.Task, agent types.AgentId, id types.TaskId) (bool, error) {
	eligible, err := inOpenScope(ctx, s, agent, id)
	if err != nil || eligible {
		return eligible, err
	}
	if task.State == orchd.TaskStateFailed {
		return scopeIncludesAgent(ctx, s, task, agent)
	}
	return false, nil
}

// pickAttemptSince returns the start time for a new attempt, kept after the last attempt's start.
func pickAttemptSince(now time.Time, task orchd.Task) int64 {
	since := now.UnixMilli()
	if len(task.Attempts) > 0 && task.Attempts[len(task.Attempts)-1].Since >= float64(since) {
		since = int64(task.Attempts[len(task.Attempts)-1].Since) + 1
	}
	return since
}

// isOpenAttemptConflict reports whether an insert failed because the task already has an open attempt.
func isOpenAttemptConflict(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "one_open_attempt") || strings.Contains(message, "unique constraint failed: task_attempts.task_id")
}

func scopeIncludesAgent(ctx context.Context, s *store.Store, task orchd.Task, agentID types.AgentId) (bool, error) {
	agent, err := s.AgentByID(ctx, agentID)
	if err != nil {
		return false, err
	}
	if agent == nil || agent.Ending != nil {
		return false, nil
	}
	if task.ScopeAgentId.Set {
		return task.ScopeAgentId.Value == string(agentID), nil
	}
	if task.ScopePackId.Set {
		return task.ScopePackId.Value == string(agent.RootAgentID), nil
	}
	if task.ScopeSpaceId.Set {
		return inOpenScope(ctx, s, agentID, types.TaskId(task.Id))
	}
	return false, nil
}

// inOpenScope reports whether task id is among the open tasks agentID's scope reaches.
func inOpenScope(ctx context.Context, s *store.Store, agentID types.AgentId, id types.TaskId) (bool, error) {
	open, err := s.OpenTasksInScope(ctx, types.ScopeQuery{AgentId: orchd.Some(string(agentID))})
	if err != nil {
		return false, err
	}
	for _, row := range open {
		if row.Id == id {
			return true, nil
		}
	}
	return false, nil
}

// NextQueuedTask selects the oldest task this agent can claim under the retry policy.
func NextQueuedTask(ctx context.Context, s *store.Store, now time.Time, agentID types.AgentId, maxRetries int, knownTasks ...[]orchd.Task) (*orchd.Task, error) {
	tasks, err := loadQueueTasks(ctx, s, now, knownTasks)
	if err != nil {
		return nil, err
	}
	eligible := []orchd.Task{}
	agent := agentID
	for _, task := range tasks {
		if task.State != orchd.TaskStateQueued && task.State != orchd.TaskStateFailed {
			continue
		}
		inScope, err := scopeIncludesAgent(ctx, s, task, agent)
		if err != nil {
			return nil, err
		}
		if !inScope {
			continue
		}
		fits, err := fitsAgent(ctx, s, task, agent)
		if err != nil {
			return nil, err
		}
		if !fits || len(task.Attempts) >= maxRetries+1 {
			continue
		}
		eligible = append(eligible, task)
	}
	sortOldestFirst(eligible)
	if len(eligible) == 0 {
		return nil, nil
	}
	return &eligible[0], nil
}

// loadQueueTasks returns the caller's known task list when it gave one, or every task otherwise.
func loadQueueTasks(ctx context.Context, s *store.Store, now time.Time, knownTasks [][]orchd.Task) ([]orchd.Task, error) {
	if len(knownTasks) > 0 && knownTasks[0] != nil {
		return knownTasks[0], nil
	}
	return ListTasks(ctx, s, now)
}

// sortOldestFirst orders tasks by creation time, then by id.
func sortOldestFirst(tasks []orchd.Task) {
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].CreatedAt == tasks[j].CreatedAt {
			return tasks[i].Id < tasks[j].Id
		}
		return tasks[i].CreatedAt < tasks[j].CreatedAt
	})
}

func openAttempt(task orchd.Task) (orchd.TaskAttempt, error) {
	if len(task.Attempts) == 0 || task.Attempts[len(task.Attempts)-1].Until.Set {
		return orchd.TaskAttempt{}, fmt.Errorf("Task %s has no open attempt", task.Id)
	}
	return task.Attempts[len(task.Attempts)-1], nil
}

func settleTaskAttempt(ctx context.Context, s *store.Store, now time.Time, id string, outcome types.TaskAttemptOutcome, values store.AttemptSettlement) (orchd.Task, error) {
	task, err := RequireTask(ctx, s, now, id)
	if err != nil {
		return orchd.Task{}, err
	}
	attempt, err := openAttempt(task)
	if err != nil {
		return orchd.Task{}, err
	}
	until := now.UnixMilli()
	if until <= int64(attempt.Since) {
		until = int64(attempt.Since) + 1
	}
	if err := s.SettleAttempt(ctx, types.TaskId(id), int64(attempt.Since), until, outcome, values); err != nil {
		return orchd.Task{}, err
	}
	return RequireTask(ctx, s, now, id)
}

// RecordTaskDone settles the open attempt as done.
func RecordTaskDone(ctx context.Context, s *store.Store, now time.Time, id string, result ...json.RawMessage) (orchd.Task, error) {
	values := store.AttemptSettlement{}
	if len(result) > 0 && result[0] != nil {
		if !json.Valid(result[0]) {
			return orchd.Task{}, errors.New("invalid JSON result")
		}
		values.Result = result[0]
	}
	return settleTaskAttempt(ctx, s, now, id, types.TaskAttemptOutcomeDone, values)
}

// RecordTaskFailure settles the open attempt as failed.
func RecordTaskFailure(ctx context.Context, s *store.Store, now time.Time, id, message string) (orchd.Task, error) {
	return settleTaskAttempt(ctx, s, now, id, types.TaskAttemptOutcomeFailed, store.AttemptSettlement{Error: orchd.Some(message)})
}
