package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ListQueued returns queued tasks, or includes completed tasks when history is requested.
func ListQueued(ctx context.Context, s *store.Store, params orchd.QueueListParams, now time.Time) (orchd.QueueListResult, error) {
	var tasks []orchd.Task
	var err error
	if params.History {
		tasks, err = queue.History(ctx, s, now)
	} else {
		tasks, err = queue.ListTasks(ctx, s, now)
	}
	return orchd.QueueListResult{Tasks: tasks}, err
}

// CancelQueuedParams names the task to cancel and who asks.
type CancelQueuedParams struct {
	Target string `json:"target"`
	By     string `json:"by"`
}

// EditQueuedParams names the task to edit, who asks and its new text.
type EditQueuedParams struct {
	Target string `json:"target"`
	By     string `json:"by"`
	Text   string `json:"text"`
}

// TakeOnQueuedParams names the task and the agent taking it on.
type TakeOnQueuedParams struct {
	Target string        `json:"target"`
	Taker  types.AgentId `json:"taker"`
}

// ReapQueuedParams names the task to reap and who asks.
type ReapQueuedParams struct {
	Target string `json:"target"`
	By     string `json:"by"`
}

func queuedTask(run func() (orchd.Task, error)) (orchd.TaskEnvelope, error) {
	task, err := run()
	if err != nil {
		return orchd.TaskEnvelope{}, err
	}
	if task.Error != "" {
		return orchd.TaskEnvelope{}, fmt.Errorf("%s", task.Error)
	}
	return orchd.TaskEnvelope{Task: task}, nil
}

// CancelQueued cancels a task at the caller's request.
func CancelQueued(ctx context.Context, s *store.Store, params CancelQueuedParams, now time.Time) (orchd.TaskEnvelope, error) {
	return queuedTask(func() (orchd.Task, error) { return queue.CancelTask(ctx, s, now, params.Target, params.By, true) })
}

// EditQueued replaces a queued task's text.
func EditQueued(ctx context.Context, s *store.Store, params EditQueuedParams, now time.Time) (orchd.TaskEnvelope, error) {
	return queuedTask(func() (orchd.Task, error) {
		return queue.EditTask(ctx, s, now, params.Target, params.By, store.TaskChanges{Text: orchd.Some(params.Text)})
	})
}

// TakeOnQueued assigns an unrunnable task to the taker's existing pack.
func TakeOnQueued(ctx context.Context, s *store.Store, params TakeOnQueuedParams, now time.Time) (orchd.TaskEnvelope, error) {
	task, err := queue.TakeOnTask(ctx, s, now, params.Target, params.Taker)
	if err != nil {
		return orchd.TaskEnvelope{}, err
	}
	return orchd.TaskEnvelope{Task: task}, nil
}

// ReapQueued explicitly removes an unrunnable task.
func ReapQueued(ctx context.Context, s *store.Store, params ReapQueuedParams) (orchd.Ok, error) {
	_, err := queue.ReapTask(ctx, s, params.Target, params.By)
	if err != nil {
		return orchd.Ok{}, err
	}
	return orchd.Ok{Ok: orchd.OkOk(true)}, nil
}

// IntakeQueued lists or changes intake consent for the caller's pack.
func IntakeQueued(ctx context.Context, s *store.Store, params orchd.QueueIntakeBody, now time.Time) (orchd.QueueIntakeResult, error) {
	agentID := types.AgentId(params.By)
	if params.Agent != "" {
		agentID = types.AgentId(params.Agent)
	}
	agent, err := s.AgentByID(ctx, agentID)
	if err != nil {
		return orchd.QueueIntakeResult{}, err
	}
	if agent == nil {
		return orchd.QueueIntakeResult{}, fmt.Errorf("Unknown agent: %s", agentID)
	}
	pack := agent.RootAgentID
	if params.Space == "" {
		intakes, err := queue.PackIntakes(ctx, s, types.PackId(pack))
		return orchd.QueueIntakeResult{Intakes: intakes}, err
	}
	var intakes []orchd.PackIntake
	if params.Close {
		intakes, err = queue.ClosePackIntake(ctx, s, now, types.PackId(pack), types.SpaceId(params.Space), types.AgentId(params.By))
	} else {
		intakes, err = queue.OpenPackIntake(ctx, s, now, types.PackId(pack), types.SpaceId(params.Space), types.AgentId(params.By))
	}
	return orchd.QueueIntakeResult{Intakes: intakes}, err
}
