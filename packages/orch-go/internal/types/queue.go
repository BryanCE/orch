package types

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// TaskScope contains exactly one typed scope.
type TaskScope struct {
	ScopeAgentId *string `json:"scopeAgentId,omitempty"`
	ScopePackId  *string `json:"scopePackId,omitempty"`
	ScopeSpaceId *string `json:"scopeSpaceId,omitempty"`
}

// NewTask is a queued task before persistence.
type NewTask struct {
	TaskScope
	Id         string          `json:"id"`
	Text       string          `json:"text"`
	Opts       json.RawMessage `json:"opts"`
	EnqueuedBy string          `json:"enqueuedBy"`
	CreatedAt  *int64          `json:"createdAt,omitempty"`
}

// TaskRow is the store shape of a task; instants are epoch milliseconds.
type TaskRow struct {
	Id           string          `json:"id"`
	Text         string          `json:"text"`
	Opts         json.RawMessage `json:"opts"`
	EnqueuedBy   string          `json:"enqueuedBy"`
	ScopeAgentId *string         `json:"scopeAgentId"`
	ScopePackId  *string         `json:"scopePackId"`
	ScopeSpaceId *string         `json:"scopeSpaceId"`
	CreatedAt    int64           `json:"createdAt"`
}

// TaskAttemptOutcome is the outcome of one task attempt.
type TaskAttemptOutcome = orchd.TaskAttemptOutcome

const (
	TaskAttemptOutcomeDone   = orchd.TaskAttemptOutcomeDone
	TaskAttemptOutcomeFailed = orchd.TaskAttemptOutcomeFailed
)

// AttemptRow is the store shape of a task attempt.
type AttemptRow struct {
	TaskId     string              `json:"taskId"`
	Since      int64               `json:"since"`
	Until      *int64              `json:"until"`
	AgentId    string              `json:"agentId"`
	DispatchId string              `json:"dispatchId"`
	Outcome    *TaskAttemptOutcome `json:"outcome"`
	Result     json.RawMessage     `json:"result"`
	Error      *string             `json:"error"`
}

// TaskState describes a queued task's state.
type TaskState = orchd.TaskState

const (
	TaskStateQueued     TaskState = orchd.TaskStateQueued
	TaskStateClaimed    TaskState = orchd.TaskStateClaimed
	TaskStateDone       TaskState = orchd.TaskStateDone
	TaskStateFailed     TaskState = orchd.TaskStateFailed
	TaskStateCancelled  TaskState = orchd.TaskStateCancelled
	TaskStateUnrunnable TaskState = orchd.TaskStateUnrunnable
)

// TASK_STATES lists the states a task may have.
var TASK_STATES = [...]TaskState{
	TaskStateQueued,
	TaskStateClaimed,
	TaskStateDone,
	TaskStateFailed,
	TaskStateCancelled,
	TaskStateUnrunnable,
}

// ScopeQuery is a single-scope read expressed in the caller's vocabulary.
type ScopeQuery struct {
	AgentId *string `json:"agentId,omitempty"`
	PackId  *string `json:"packId,omitempty"`
	SpaceId *string `json:"spaceId,omitempty"`
}

// TaskScopeSelection is an optional selection of scope dimensions.
type TaskScopeSelection struct {
	AgentId *string `json:"agentId,omitempty"`
	PackId  *string `json:"packId,omitempty"`
	SpaceId *string `json:"spaceId,omitempty"`
}

// TaskOptions are the validated options for a queued task.
type TaskOptions = orchd.TaskOptions
