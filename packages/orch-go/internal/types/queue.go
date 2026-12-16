package types

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// TaskScope contains exactly one typed scope.
type TaskScope struct {
	ScopeAgentId orchd.Optional[string] `json:"scopeAgentId,omitzero"`
	ScopePackId  orchd.Optional[string] `json:"scopePackId,omitzero"`
	ScopeSpaceId orchd.Optional[string] `json:"scopeSpaceId,omitzero"`
}

// NewTask is a queued task before persistence.
type NewTask struct {
	TaskScope
	Id         string          `json:"id"`
	Text       string          `json:"text"`
	Opts       json.RawMessage `json:"opts"`
	EnqueuedBy string          `json:"enqueuedBy"`
	CreatedAt  int64           `json:"createdAt"`
}

// TaskId identifies a queued task.
type TaskId string

// TaskRow is the store shape of a task; instants are epoch milliseconds.
type TaskRow struct {
	Id           string                 `json:"id"`
	Text         string                 `json:"text"`
	Opts         json.RawMessage        `json:"opts"`
	EnqueuedBy   string                 `json:"enqueuedBy"`
	ScopeAgentId orchd.Optional[string] `json:"scopeAgentId"`
	ScopePackId  orchd.Optional[string] `json:"scopePackId"`
	ScopeSpaceId orchd.Optional[string] `json:"scopeSpaceId"`
	CreatedAt    int64                  `json:"createdAt"`
}

// TaskAttemptOutcome is the outcome of one task attempt.
type TaskAttemptOutcome = orchd.TaskAttemptOutcome

const (
	TaskAttemptOutcomeDone   = orchd.TaskAttemptOutcomeDone
	TaskAttemptOutcomeFailed = orchd.TaskAttemptOutcomeFailed
)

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

// ScopeQuery is a single-scope read expressed in the caller's vocabulary.
type ScopeQuery struct {
	AgentId orchd.Optional[string] `json:"agentId,omitzero"`
	PackId  orchd.Optional[string] `json:"packId,omitzero"`
	SpaceId orchd.Optional[string] `json:"spaceId,omitzero"`
}

// TaskScopeSelection is an optional selection of scope dimensions.
type TaskScopeSelection struct {
	AgentId string `json:"agentId,omitempty"`
	PackId  string `json:"packId,omitempty"`
	SpaceId string `json:"spaceId,omitempty"`
}

// TaskOptions are the validated options for a queued task.
type TaskOptions = orchd.TaskOptions
