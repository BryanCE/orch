// Package queue ports the queue module's task recording and listing functions.
package queue

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// STALE_TASK_AGE_MS is the age at which a queued task is considered stale.
const STALE_TASK_AGE_MS int64 = 24 * 60 * 60 * 1000

// TaskRec is a queued task and its current state.
type TaskRec = orchd.Task

// TaskOptions are the validated options for a queued task.
type TaskOptions = orchd.TaskOptions

// PackIntakeRec is a period during which a pack accepted queued tasks.
type PackIntakeRec = orchd.PackIntake

// RequireTask returns the task with this id, or an error when it is unknown.
func RequireTask(ctx context.Context, s *store.Store, id string) (orchd.Task, error) {
	row, err := s.TaskByID(ctx, id)
	if err != nil {
		return orchd.Task{}, err
	}
	if row == nil {
		return orchd.Task{}, fmt.Errorf("Unknown queue task: %s", id)
	}
	return mapTask(ctx, s, *row, nil)
}

func mapTask(ctx context.Context, s *store.Store, row types.TaskRow, knownState *types.TaskState) (orchd.Task, error) {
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
	mapped := make([]orchd.TaskAttempt, 0, len(attempts))
	updatedAt := row.CreatedAt
	for _, attempt := range attempts {
		updatedAt = attempt.Since
		if attempt.Until != nil {
			updatedAt = *attempt.Until
		}
		var result *orchd.JsonValue
		if len(attempt.Result) > 0 {
			var value orchd.JsonValue
			if json.Unmarshal(attempt.Result, &value) == nil {
				result = &value
			}
		}
		item := orchd.TaskAttempt{Since: float64(attempt.Since), AgentId: attempt.AgentId, DispatchId: attempt.DispatchId, Result: result, Error: attempt.Error, Outcome: (*orchd.TaskAttemptOutcome)(nil)}
		if attempt.Until != nil {
			until := float64(*attempt.Until)
			item.Until = &until
		}
		if attempt.Outcome != nil {
			outcome := orchd.TaskAttemptOutcome(*attempt.Outcome)
			item.Outcome = &outcome
		}
		mapped = append(mapped, item)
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
		Id: row.Id, Text: row.Text, Opts: opts, EnqueuedBy: row.EnqueuedBy,
		ScopeAgentId: row.ScopeAgentId, ScopePackId: row.ScopePackId, ScopeSpaceId: row.ScopeSpaceId,
		CreatedAt: time.UnixMilli(row.CreatedAt).UTC().Format("2006-01-02T15:04:05.000Z"),
		UpdatedAt: time.UnixMilli(updatedAt).UTC().Format("2006-01-02T15:04:05.000Z"),
		State:     orchd.TaskState(state), Stale: state == types.TaskStateQueued && time.Now().UnixMilli()-row.CreatedAt >= STALE_TASK_AGE_MS,
		Attempts: mapped,
	}, nil
}

// PackIntakes returns every intake a pack has recorded, open and closed, oldest first.
func PackIntakes(ctx context.Context, s *store.Store, packID string) ([]orchd.PackIntake, error) {
	rows, err := s.IntakesOf(ctx, packID)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.PackIntake, 0, len(rows))
	for _, row := range rows {
		result = append(result, orchd.PackIntake{PackId: row.PackID, SpaceId: row.SpaceID, Since: float64(row.Since), Until: floatPtrFloat(row.Until)})
	}
	return result, nil
}

func floatPtrFloat(value *int64) *float64 {
	if value == nil {
		return nil
	}
	converted := float64(*value)
	return &converted
}

func packsOpenTo(ctx context.Context, s *store.Store, enqueuer types.AgentRow) (map[string]struct{}, error) {
	packs := map[string]struct{}{enqueuer.RootAgentID: {}}
	leases, err := s.LeasesByOrch(ctx, enqueuer.ID)
	if err != nil {
		return nil, err
	}
	for _, lease := range leases {
		held, err := s.AgentByID(ctx, lease.AgentID)
		if err != nil {
			return nil, err
		}
		if held != nil && held.Ending == nil {
			packs[held.RootAgentID] = struct{}{}
		}
	}
	return packs, nil
}

func spaceOf(ctx context.Context, s *store.Store, agentID string) (*string, error) {
	space, err := s.CurrentSpace(ctx, agentID)
	if err != nil || space == nil {
		return nil, err
	}
	return &space.SpaceID, nil
}

func selectedScope(ctx context.Context, s *store.Store, enqueuedBy string, selection types.TaskScopeSelection) (types.TaskScope, error) {
	enqueuer, err := s.AgentByID(ctx, enqueuedBy)
	if err != nil {
		return types.TaskScope{}, err
	}
	if enqueuer == nil {
		return types.TaskScope{}, fmt.Errorf("Unknown task enqueuer: %s", enqueuedBy)
	}
	chosen := 0
	for _, value := range []*string{selection.AgentId, selection.PackId, selection.SpaceId} {
		if value != nil {
			chosen++
		}
	}
	if chosen > 1 {
		return types.TaskScope{}, errors.New("A task must select exactly one scope")
	}
	if selection.AgentId != nil {
		lease, err := s.CurrentLease(ctx, *selection.AgentId)
		if err != nil {
			return types.TaskScope{}, err
		}
		if *selection.AgentId != enqueuedBy && (lease == nil || lease.OrchID != enqueuedBy) {
			return types.TaskScope{}, fmt.Errorf("Agent-scoped enqueue requires the lease for %s", *selection.AgentId)
		}
		return types.TaskScope{ScopeAgentId: selection.AgentId}, nil
	}
	if selection.PackId != nil {
		packs, err := packsOpenTo(ctx, s, *enqueuer)
		if err != nil {
			return types.TaskScope{}, err
		}
		if _, ok := packs[*selection.PackId]; !ok {
			return types.TaskScope{}, fmt.Errorf("Pack-scoped enqueue requires holding a live agent in pack %s", *selection.PackId)
		}
		return types.TaskScope{ScopePackId: selection.PackId}, nil
	}
	if selection.SpaceId != nil {
		space, err := spaceOf(ctx, s, enqueuedBy)
		if err != nil {
			return types.TaskScope{}, err
		}
		if space == nil || *space != *selection.SpaceId {
			return types.TaskScope{}, fmt.Errorf("Space-scoped enqueue requires the enqueuer to be in space %s", *selection.SpaceId)
		}
		return types.TaskScope{ScopeSpaceId: selection.SpaceId}, nil
	}
	return types.TaskScope{ScopePackId: &enqueuer.RootAgentID}, nil
}

func requirePackRight(ctx context.Context, s *store.Store, packID, byAgentID string) error {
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
	if _, ok := packs[packID]; !ok {
		return fmt.Errorf("Recording intake for pack %s requires holding a live agent in it", packID)
	}
	return nil
}

// OpenPackIntake records that a pack accepts tasks from a space.
func OpenPackIntake(ctx context.Context, s *store.Store, packID, spaceID, byAgentID string, since ...int64) ([]orchd.PackIntake, error) {
	if err := requirePackRight(ctx, s, packID, byAgentID); err != nil {
		return nil, err
	}
	at := time.Now().UnixMilli()
	if len(since) > 0 {
		at = since[0]
	}
	if err := s.OpenIntake(ctx, packID, spaceID, at); err != nil {
		return nil, err
	}
	return PackIntakes(ctx, s, packID)
}

// ClosePackIntake withdraws a pack's consent to consume tasks from a space.
func ClosePackIntake(ctx context.Context, s *store.Store, packID, spaceID, byAgentID string, until ...int64) ([]orchd.PackIntake, error) {
	if err := requirePackRight(ctx, s, packID, byAgentID); err != nil {
		return nil, err
	}
	intakes, err := PackIntakes(ctx, s, packID)
	if err != nil {
		return nil, err
	}
	var since *int64
	for _, intake := range intakes {
		if intake.SpaceId == spaceID && intake.Until == nil {
			value := int64(intake.Since)
			since = &value
			break
		}
	}
	if since == nil {
		return nil, fmt.Errorf("Pack %s has no open intake for space %s", packID, spaceID)
	}
	at := time.Now().UnixMilli()
	if len(until) > 0 {
		at = until[0]
	}
	if at < *since+1 {
		at = *since + 1
	}
	if err := s.CloseIntake(ctx, packID, spaceID, at); err != nil {
		return nil, err
	}
	return PackIntakes(ctx, s, packID)
}

// AddTask enqueues one text under one typed scope.
func AddTask(ctx context.Context, s *store.Store, text string, opts orchd.TaskOptions, enqueuedBy string, scope types.TaskScopeSelection) (orchd.Task, error) {
	tasks, err := AddTasks(ctx, s, []string{text}, opts, enqueuedBy, scope)
	if err != nil {
		return orchd.Task{}, err
	}
	return tasks[0], nil
}

// AddTasks enqueues every text, in order, under one scope and one set of options.
func AddTasks(ctx context.Context, s *store.Store, texts []string, opts orchd.TaskOptions, enqueuedBy string, scope types.TaskScopeSelection) ([]orchd.Task, error) {
	if len(texts) == 0 {
		return nil, errors.New("task texts must not be empty")
	}
	selected, err := selectedScope(ctx, s, enqueuedBy, scope)
	if err != nil {
		return nil, err
	}
	createdAt := time.Now().UnixMilli()
	ids := make([]string, len(texts))
	err = s.WithTransaction(ctx, func(tx *sql.Tx) error {
		for index, text := range texts {
			id, err := newUUID()
			if err != nil {
				return err
			}
			ids[index] = id
			encoded, err := json.Marshal(opts)
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO tasks (id, text, opts, enqueued_by, scope_agent_id, scope_pack_id, scope_space_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", id, text, string(encoded), enqueuedBy, selected.ScopeAgentId, selected.ScopePackId, selected.ScopeSpaceId, createdAt+int64(index))
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	result := make([]orchd.Task, 0, len(ids))
	for _, id := range ids {
		task, err := RequireTask(ctx, s, id)
		if err != nil {
			return nil, err
		}
		result = append(result, task)
	}
	return result, nil
}

// ListTasks returns all tasks in queue order.
func ListTasks(ctx context.Context, s *store.Store) ([]orchd.Task, error) {
	rows, err := s.AllTasks(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.Task, 0, len(rows))
	for _, row := range rows {
		state := row.State
		task, err := mapTask(ctx, s, row.TaskRow, &state)
		if err != nil {
			return nil, err
		}
		result = append(result, task)
	}
	return result, nil
}

// History returns tasks that are done, failed, or cancelled.
func History(ctx context.Context, s *store.Store) ([]orchd.Task, error) {
	tasks, err := ListTasks(ctx, s)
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

func newUUID() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	data[6] = data[6]&0x0f | 0x40
	data[8] = data[8]&0x3f | 0x80
	encoded := hex.EncodeToString(data[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}
