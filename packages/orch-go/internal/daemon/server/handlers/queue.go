package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// ListQueued returns queued tasks, or includes completed tasks when history is requested.
func ListQueued(ctx context.Context, s *store.Store, params orchd.QueueListParams) (orchd.QueueListResult, error) {
	var tasks []orchd.Task
	var err error
	if params.History {
		tasks, err = queue.History(ctx, s)
	} else {
		tasks, err = queue.ListTasks(ctx, s)
	}
	return orchd.QueueListResult{Tasks: tasks}, err
}

type cancelQueuedParams struct {
	Target string `json:"target"`
	By     string `json:"by"`
}
type editQueuedParams struct {
	Target string `json:"target"`
	By     string `json:"by"`
	Text   string `json:"text"`
}
type takeOnQueuedParams struct {
	Target string `json:"target"`
	Taker  string `json:"taker"`
}
type reapQueuedParams struct {
	Target string `json:"target"`
	By     string `json:"by"`
}

// CancelQueued cancels a task at the caller's request.
func CancelQueued(ctx context.Context, s *store.Store, params cancelQueuedParams) (orchd.TaskEnvelope, error) {
	task, err := queue.CancelTask(ctx, s, params.Target, params.By, true)
	if err != nil {
		return orchd.TaskEnvelope{}, err
	}
	if task.Error != nil {
		return orchd.TaskEnvelope{}, fmt.Errorf("%s", *task.Error)
	}
	return orchd.TaskEnvelope{Task: task}, nil
}

// EditQueued replaces a queued task's text.
func EditQueued(ctx context.Context, s *store.Store, params editQueuedParams) (orchd.TaskEnvelope, error) {
	task, err := queue.EditTask(ctx, s, params.Target, params.By, store.TaskChanges{Text: &params.Text})
	if err != nil {
		return orchd.TaskEnvelope{}, err
	}
	if task.Error != nil {
		return orchd.TaskEnvelope{}, fmt.Errorf("%s", *task.Error)
	}
	return orchd.TaskEnvelope{Task: task}, nil
}

// TakeOnQueued assigns an unrunnable task to the taker's existing pack.
func TakeOnQueued(ctx context.Context, s *store.Store, params takeOnQueuedParams) (orchd.TaskEnvelope, error) {
	task, err := queue.TakeOnTask(ctx, s, params.Target, params.Taker)
	if err != nil {
		return orchd.TaskEnvelope{}, err
	}
	return orchd.TaskEnvelope{Task: task}, nil
}

// ReapQueued explicitly removes an unrunnable task.
func ReapQueued(ctx context.Context, s *store.Store, params reapQueuedParams) (orchd.Ok, error) {
	_, err := queue.ReapTask(ctx, s, params.Target, params.By)
	if err != nil {
		return orchd.Ok{}, err
	}
	return orchd.Ok{Ok: orchd.OkOk(true)}, nil
}

// IntakeQueued lists or changes intake consent for the caller's pack.
func IntakeQueued(ctx context.Context, s *store.Store, params orchd.QueueIntakeBody) (orchd.QueueIntakeResult, error) {
	agentID := params.By
	if params.Agent != nil {
		agentID = *params.Agent
	}
	agent, err := s.AgentByID(ctx, agentID)
	if err != nil {
		return orchd.QueueIntakeResult{}, err
	}
	if agent == nil {
		return orchd.QueueIntakeResult{}, fmt.Errorf("Unknown agent: %s", agentID)
	}
	pack := agent.RootAgentID
	if params.Space == nil {
		intakes, err := queue.PackIntakes(ctx, s, pack)
		return orchd.QueueIntakeResult{Intakes: intakes}, err
	}
	var intakes []orchd.PackIntake
	if params.Close {
		intakes, err = queue.ClosePackIntake(ctx, s, pack, *params.Space, params.By)
	} else {
		intakes, err = queue.OpenPackIntake(ctx, s, pack, *params.Space, params.By)
	}
	return orchd.QueueIntakeResult{Intakes: intakes}, err
}
