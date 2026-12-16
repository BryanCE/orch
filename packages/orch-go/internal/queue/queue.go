// Package queue ports the queue module's task recording and listing functions.
package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// stale_task_age_ms is the age at which a queued task is considered stale.
const stale_task_age_ms int64 = 24 * 60 * 60 * 1000

// RequireTask returns the task with this id, or an error when it is unknown.
func RequireTask(ctx context.Context, s *store.Store, now time.Time, id string) (orchd.Task, error) {
	row, err := s.TaskByID(ctx, types.TaskId(id))
	if err != nil {
		return orchd.Task{}, err
	}
	if row == nil {
		return orchd.Task{}, fmt.Errorf("Unknown queue task: %s", id)
	}
	return mapTask(ctx, s, now, *row, nil)
}

func mapTask(ctx context.Context, s *store.Store, now time.Time, row types.TaskRow, knownState *types.TaskState) (orchd.Task, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(row.Opts, &object); err != nil || object == nil {
		return orchd.Task{}, fmt.Errorf("Malformed task options for task %s", row.Id)
	}
	var opts orchd.TaskOptions
	if err := json.Unmarshal(row.Opts, &opts); err != nil {
		return orchd.Task{}, fmt.Errorf("Malformed task options for task %s", row.Id)
	}
	attempts, err := s.AttemptsOf(ctx, row.Id)
	if err != nil {
		return orchd.Task{}, err
	}
	updatedAt := row.CreatedAt
	protocolAttempts := make([]orchd.TaskAttempt, len(attempts))
	for index, attempt := range attempts {
		updatedAt = int64(attempt.Since)
		if attempt.Until.Set {
			updatedAt = int64(attempt.Until.Value)
		}
		protocolAttempts[index] = attempt.TaskAttempt
	}
	var state types.TaskState
	if knownState != nil {
		state = *knownState
	} else {
		known, err := s.TaskState(ctx, row.Id)
		if err != nil {
			return orchd.Task{}, err
		}
		state = types.TaskStateQueued
		if known != nil {
			state = *known
		}
	}
	return orchd.Task{
		Id: string(row.Id), Text: row.Text, Opts: opts, EnqueuedBy: row.EnqueuedBy,
		ScopeAgentId: row.ScopeAgentId, ScopePackId: row.ScopePackId, ScopeSpaceId: row.ScopeSpaceId,
		CreatedAt: time.UnixMilli(row.CreatedAt).UTC().Format("2006-01-02T15:04:05.000Z"),
		UpdatedAt: time.UnixMilli(updatedAt).UTC().Format("2006-01-02T15:04:05.000Z"),
		State:     orchd.TaskState(state), Stale: state == types.TaskStateQueued && now.UnixMilli()-row.CreatedAt >= stale_task_age_ms,
		Attempts: protocolAttempts,
	}, nil
}

// PackIntakes returns every intake a pack has recorded, open and closed, oldest first.
func PackIntakes(ctx context.Context, s *store.Store, packID types.PackId) ([]orchd.PackIntake, error) {
	rows, err := s.IntakesOf(ctx, packID)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func packsOpenTo(ctx context.Context, s *store.Store, enqueuer types.AgentRow) (map[string]struct{}, error) {
	packs := map[string]struct{}{string(enqueuer.RootAgentID): {}}
	leases, err := s.LeasesByOrch(ctx, types.OrchId(enqueuer.ID))
	if err != nil {
		return nil, err
	}
	for _, lease := range leases {
		held, err := s.AgentByID(ctx, lease.AgentID)
		if err != nil {
			return nil, err
		}
		if held != nil && held.Ending == nil {
			packs[string(held.RootAgentID)] = struct{}{}
		}
	}
	return packs, nil
}

func spaceOf(ctx context.Context, s *store.Store, agentID types.AgentId) (*string, error) {
	space, err := s.CurrentSpace(ctx, agentID)
	if err != nil || space == nil {
		return nil, err
	}
	value := string(space.SpaceID)
	return &value, nil
}

func selectedScope(ctx context.Context, s *store.Store, enqueuedBy types.AgentId, selection types.TaskScopeSelection) (types.TaskScope, error) {
	enqueuer, err := s.AgentByID(ctx, enqueuedBy)
	if err != nil {
		return types.TaskScope{}, err
	}
	if enqueuer == nil {
		return types.TaskScope{}, fmt.Errorf("Unknown task enqueuer: %s", enqueuedBy)
	}
	if err := requireSingleScope(selection); err != nil {
		return types.TaskScope{}, err
	}
	if selection.AgentId != "" {
		return agentScopeFor(ctx, s, enqueuedBy, selection.AgentId)
	}
	if selection.PackId != "" {
		return packScopeFor(ctx, s, *enqueuer, types.AgentId(selection.PackId))
	}
	if selection.SpaceId != "" {
		return spaceScopeFor(ctx, s, enqueuedBy, spaceID(selection.SpaceId))
	}
	return types.TaskScope{ScopePackId: orchd.Some(string(enqueuer.RootAgentID))}, nil
}

// requireSingleScope returns an error when a selection names more than one scope.
func requireSingleScope(selection types.TaskScopeSelection) error {
	chosen := 0
	for _, value := range []string{string(selection.AgentId), string(selection.PackId), string(selection.SpaceId)} {
		if value != "" {
			chosen++
		}
	}
	if chosen > 1 {
		return errors.New("A task must select exactly one scope")
	}
	return nil
}

// spaceID names a space a task is scoped to.
type spaceID string

// agentScopeFor returns an agent scope when the enqueuer is that agent or holds its lease.
func agentScopeFor(ctx context.Context, s *store.Store, enqueuedBy types.AgentId, agentID types.AgentId) (types.TaskScope, error) {
	lease, err := s.CurrentLease(ctx, agentID)
	if err != nil {
		return types.TaskScope{}, err
	}
	if agentID != enqueuedBy && (lease == nil || lease.OrchID != types.OrchId(enqueuedBy)) {
		return types.TaskScope{}, fmt.Errorf("Agent-scoped enqueue requires the lease for %s", agentID)
	}
	return types.TaskScope{ScopeAgentId: orchd.Some(string(agentID))}, nil
}

// packScopeFor returns a pack scope when the enqueuer holds a live agent in that pack.
func packScopeFor(ctx context.Context, s *store.Store, enqueuer types.AgentRow, packID types.AgentId) (types.TaskScope, error) {
	packs, err := packsOpenTo(ctx, s, enqueuer)
	if err != nil {
		return types.TaskScope{}, err
	}
	if _, ok := packs[string(packID)]; !ok {
		return types.TaskScope{}, fmt.Errorf("Pack-scoped enqueue requires holding a live agent in pack %s", packID)
	}
	return types.TaskScope{ScopePackId: orchd.Some(string(packID))}, nil
}

// spaceScopeFor returns a space scope when the enqueuer is in that space.
func spaceScopeFor(ctx context.Context, s *store.Store, enqueuedBy types.AgentId, space spaceID) (types.TaskScope, error) {
	current, err := spaceOf(ctx, s, enqueuedBy)
	if err != nil {
		return types.TaskScope{}, err
	}
	if current == nil || *current != string(space) {
		return types.TaskScope{}, fmt.Errorf("Space-scoped enqueue requires the enqueuer to be in space %s", space)
	}
	return types.TaskScope{ScopeSpaceId: orchd.Some(string(space))}, nil
}

func requirePackRight(ctx context.Context, s *store.Store, packID, byAgentID types.AgentId) error {
	actor, err := s.AgentByID(ctx, byAgentID)
	if err != nil {
		return err
	}
	if actor == nil || actor.Ending != nil {
		return fmt.Errorf("Unknown live agent: %s", byAgentID)
	}
	packs, err := packsOpenTo(ctx, s, *actor)
	if err != nil {
		return err
	}
	if _, ok := packs[string(packID)]; !ok {
		return fmt.Errorf("Recording intake for pack %s requires holding a live agent in it", packID)
	}
	return nil
}

// OpenPackIntake records that a pack accepts tasks from a space.
func OpenPackIntake(ctx context.Context, s *store.Store, now time.Time, packID types.PackId, spaceID types.SpaceId, byAgentID types.AgentId) ([]orchd.PackIntake, error) {
	if err := requirePackRight(ctx, s, types.AgentId(packID), byAgentID); err != nil {
		return nil, err
	}
	at := now.UnixMilli()
	if err := s.OpenIntake(ctx, packID, spaceID, at); err != nil {
		return nil, err
	}
	return PackIntakes(ctx, s, packID)
}

// ClosePackIntake withdraws a pack's consent to consume tasks from a space.
func ClosePackIntake(ctx context.Context, s *store.Store, now time.Time, packID types.PackId, spaceID types.SpaceId, byAgentID types.AgentId) ([]orchd.PackIntake, error) {
	if err := requirePackRight(ctx, s, types.AgentId(packID), byAgentID); err != nil {
		return nil, err
	}
	intakes, err := PackIntakes(ctx, s, packID)
	if err != nil {
		return nil, err
	}
	var since *int64
	for _, intake := range intakes {
		if intake.SpaceId == string(spaceID) && !intake.Until.Set {
			value := int64(intake.Since)
			since = &value
			break
		}
	}
	if since == nil {
		return nil, fmt.Errorf("Pack %s has no open intake for space %s", packID, spaceID)
	}
	at := now.UnixMilli()
	if at < *since+1 {
		at = *since + 1
	}
	if err := s.CloseIntake(ctx, packID, spaceID, at); err != nil {
		return nil, err
	}
	return PackIntakes(ctx, s, packID)
}

// AddTasks enqueues every text, in order, under one scope and one set of options.
func AddTasks(ctx context.Context, s *store.Store, now time.Time, texts []string, opts orchd.TaskOptions, enqueuedBy string, scope types.TaskScopeSelection) ([]orchd.Task, error) {
	if len(texts) == 0 {
		return nil, errors.New("task texts must not be empty")
	}
	selected, err := selectedScope(ctx, s, types.AgentId(enqueuedBy), scope)
	if err != nil {
		return nil, err
	}
	createdAt := now.UnixMilli()
	ids := make([]string, len(texts))
	err = s.Atomically(ctx, func(ctx context.Context) error {
		for index, text := range texts {
			id := util.RandomUUID()
			ids[index] = id
			encoded, err := json.Marshal(opts)
			if err != nil {
				return err
			}
			created := createdAt + int64(index)
			err = s.EnqueueTask(ctx, types.NewTask{TaskScope: selected, Id: types.TaskId(id), Text: text, Opts: encoded, EnqueuedBy: enqueuedBy, CreatedAt: created})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return util.MapErr(ids, func(id string) (orchd.Task, error) {
		return RequireTask(ctx, s, now, id)
	})
}

// ListTasks returns all tasks in queue order.
func ListTasks(ctx context.Context, s *store.Store, now time.Time) ([]orchd.Task, error) {
	rows, err := s.AllTasks(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.Task, 0, len(rows))
	for _, row := range rows {
		state := row.State
		task, err := mapTask(ctx, s, now, row.TaskRow, &state)
		if err != nil {
			return nil, err
		}
		result = append(result, task)
	}
	return result, nil
}

// History returns tasks that are done, failed, or cancelled.
func History(ctx context.Context, s *store.Store, now time.Time) ([]orchd.Task, error) {
	tasks, err := ListTasks(ctx, s, now)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.Task, 0)
	for _, task := range tasks {
		if task.State == orchd.TaskStateDone || task.State == orchd.TaskStateFailed || task.State == orchd.TaskStateCancelled {
			result = append(result, task)
		}
	}
	return result, nil
}
