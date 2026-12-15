package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func encodeTaskJSON(value json.RawMessage) (string, error) {
	if !json.Valid(value) {
		return "", errors.New("task JSON value is not serializable")
	}
	return string(value), nil
}

func parseTaskJSON(value, label string) (json.RawMessage, error) {
	if !json.Valid([]byte(value)) {
		return nil, fmt.Errorf("Malformed %s row: invalid JSON", label)
	}
	return json.RawMessage(value), nil
}

func taskRecord(row TasksRow) (types.TaskRow, error) {
	opts, err := parseTaskJSON(row.Opts, "task")
	if err != nil {
		return types.TaskRow{}, err
	}
	return types.TaskRow{Id: row.ID, Text: row.Text, Opts: opts, EnqueuedBy: row.EnqueuedBy, ScopeAgentId: row.ScopeAgentID, ScopePackId: row.ScopePackID, ScopeSpaceId: row.ScopeSpaceID, CreatedAt: row.CreatedAt}, nil
}

type TaskAttemptRow struct {
	orchd.TaskAttempt
	TaskID types.TaskId `json:"taskId"`
}

func attemptRecord(row TaskAttemptsRow) (TaskAttemptRow, error) {
	var outcome *orchd.TaskAttemptOutcome
	if row.Outcome != nil {
		if *row.Outcome != "done" && *row.Outcome != "failed" {
			return TaskAttemptRow{}, fmt.Errorf("Malformed task attempt row: outcome %q", *row.Outcome)
		}
		value := orchd.TaskAttemptOutcome(*row.Outcome)
		outcome = &value
	}
	var result *orchd.JsonValue
	if row.Result != nil {
		parsed, err := parseTaskJSON(*row.Result, "task attempt")
		if err != nil {
			return TaskAttemptRow{}, err
		}
		var decoded orchd.JsonValue
		if err := json.Unmarshal(parsed, &decoded); err != nil {
			return TaskAttemptRow{}, err
		}
		result = &decoded
	}
	attempt := orchd.TaskAttempt{Since: float64(row.Since), AgentId: row.AgentID, DispatchId: row.DispatchID, Outcome: outcome, Result: result, Error: row.Error}
	if row.Until != nil {
		until := float64(*row.Until)
		attempt.Until = &until
	}
	return TaskAttemptRow{TaskAttempt: attempt, TaskID: types.TaskId(row.TaskID)}, nil
}

func (s *Store) taskIDsInState(ctx context.Context, state types.TaskState) ([]string, error) {
	return queryRows(ctx, s.db, stmt("SELECT task_id FROM task_states WHERE state = ?", state), scanValue[string])
}

func (s *Store) execOne(ctx context.Context, statement string, args []any, refusal string) error {
	result, err := s.db.ExecContext(ctx, statement, args...)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New(refusal)
	}
	return nil
}

func (s *Store) changeUnrunnable(ctx context.Context, statement string, args ...any) error {
	ids, err := s.taskIDsInState(ctx, types.TaskStateUnrunnable)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errors.New("task is not unrunnable")
	}
	for _, id := range ids {
		args = append(args, id)
	}
	return s.execOne(ctx, statement+placeholders(len(ids))+")", args, "task is not unrunnable")
}

// EnqueueTask stores a task in the queue.
func (s *Store) EnqueueTask(ctx context.Context, input types.NewTask) error {
	return enqueueTask(ctx, s.db, input)
}

// enqueueTask stores a task through q: the database, or the transaction of a unit of work.
func enqueueTask(ctx context.Context, q queryer, input types.NewTask) error {
	opts, err := encodeTaskJSON(input.Opts)
	if err != nil {
		return err
	}
	createdAt := time.Now().UnixMilli()
	if input.CreatedAt != nil {
		createdAt = *input.CreatedAt
	}
	_, err = q.ExecContext(ctx, "INSERT INTO tasks (id, text, opts, enqueued_by, scope_agent_id, scope_pack_id, scope_space_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", input.Id, input.Text, opts, input.EnqueuedBy, input.ScopeAgentId, input.ScopePackId, input.ScopeSpaceId, createdAt)
	return err
}

// TaskChanges contains fields that may be changed on a queued task.
type TaskChanges struct {
	Text *string
	Opts json.RawMessage
}

// UpdateTask changes a queued task owned by its enqueuer.
func (s *Store) UpdateTask(ctx context.Context, taskID, byAgentID string, changes TaskChanges) error {
	sets := make([]string, 0, 2)
	args := make([]any, 0, 4)
	if changes.Text != nil {
		sets = append(sets, "text = ?")
		args = append(args, *changes.Text)
	}
	if changes.Opts != nil {
		opts, err := encodeTaskJSON(changes.Opts)
		if err != nil {
			return err
		}
		sets = append(sets, "opts = ?")
		args = append(args, opts)
	}
	if len(sets) == 0 {
		return nil
	}
	ids, err := s.taskIDsInState(ctx, types.TaskStateQueued)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errors.New("task is not editable by this enqueuer")
	}
	args = append(args, taskID, byAgentID)
	query := "UPDATE tasks SET " + strings.Join(sets, ", ") + " WHERE id = ? AND enqueued_by = ? AND id IN (" + placeholders(len(ids)) + ")"
	for _, id := range ids {
		args = append(args, id)
	}
	return s.execOne(ctx, query, args, "task is not editable by this enqueuer")
}

func placeholders(count int) string { return strings.TrimRight(strings.Repeat("?,", count), ",") }

// RescopeTask re-scopes an unrunnable task to a live taker's pack.
func (s *Store) RescopeTask(ctx context.Context, taskID, packID string) error {
	return s.changeUnrunnable(ctx, "UPDATE tasks SET scope_agent_id = NULL, scope_pack_id = ?, scope_space_id = NULL WHERE id = ? AND id IN (", packID, taskID)
}

// DeleteUnrunnableTask explicitly removes an unrunnable task.
func (s *Store) DeleteUnrunnableTask(ctx context.Context, taskID string) (bool, error) {
	err := s.changeUnrunnable(ctx, "DELETE FROM tasks WHERE id = ? AND id IN (", taskID)
	return err == nil, err
}

// InsertAttempt records a task attempt.
func (s *Store) InsertAttempt(ctx context.Context, taskID, agentID, dispatchID string, since int64) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO task_attempts (task_id, since, agent_id, dispatch_id) VALUES (?, ?, ?, ?)", taskID, since, agentID, dispatchID)
	return err
}

// AttemptSettlement carries the optional result and error for a settled attempt.
type AttemptSettlement struct {
	Result json.RawMessage
	Error  *string
}

// SettleAttempt closes an open task attempt.
func (s *Store) SettleAttempt(ctx context.Context, taskID string, since, until int64, outcome types.TaskAttemptOutcome, values AttemptSettlement) error {
	var resultText any
	if outcome == types.TaskAttemptOutcomeDone && values.Result != nil {
		encoded, err := encodeTaskJSON(values.Result)
		if err != nil {
			return err
		}
		resultText = encoded
	}
	var storedError any
	if outcome == types.TaskAttemptOutcomeFailed && values.Error != nil {
		storedError = *values.Error
	}
	return s.execOne(ctx, "UPDATE task_attempts SET until = ?, outcome = ?, result = ?, error = ? WHERE task_id = ? AND since = ? AND until IS NULL", []any{until, outcome, resultText, storedError, taskID, since}, "open task attempt not found")
}

// InsertCancellation records task cancellation.
func (s *Store) InsertCancellation(ctx context.Context, taskID, cancelledBy string, cancelledAt int64) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO task_cancellations (task_id, cancelled_at, cancelled_by) VALUES (?, ?, ?)", taskID, cancelledAt, cancelledBy)
	return err
}

// TaskState returns a task's state, or nil when it has no state row.
func (s *Store) TaskState(ctx context.Context, taskID string) (*types.TaskState, error) {
	state, found, err := queryRow(ctx, s.db, stmt("SELECT state FROM task_states WHERE task_id = ?", taskID), scanValue[sql.NullString])
	if err == nil && (!found || !state.Valid) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, known := range orchd.TaskStateValues {
		if state.String == string(known) {
			value := known
			return &value, nil
		}
	}
	return nil, errors.New("Malformed task state row")
}

// TaskByID returns one task by id.
func (s *Store) TaskByID(ctx context.Context, taskID string) (*types.TaskRow, error) {
	return queryRecord(ctx, s.db, stmt("SELECT "+TasksColumns+" FROM tasks WHERE id = ?", taskID), ScanTasks, taskRecord)
}

// AgentsInTaskScope returns agents currently targeted by a task's scope.
func (s *Store) AgentsInTaskScope(ctx context.Context, taskID string) ([]string, error) {
	task, err := s.TaskByID(ctx, taskID)
	if err != nil || task == nil {
		return []string{}, err
	}
	var query string
	var args []any
	switch {
	case task.ScopeAgentId != nil:
		// A direct scope is returned even if no agent row exists.
		return []string{*task.ScopeAgentId}, nil
	case task.ScopePackId != nil:
		query = "SELECT id FROM agents WHERE root_agent_id = ?"
		args = []any{*task.ScopePackId}
	case task.ScopeSpaceId != nil:
		query = "SELECT DISTINCT agents.id FROM agents INNER JOIN pack_intakes ON pack_intakes.pack_id = agents.root_agent_id WHERE pack_intakes.space_id = ? AND pack_intakes.until IS NULL"
		args = []any{*task.ScopeSpaceId}
	default:
		return []string{}, nil
	}
	return queryRows(ctx, s.db, stmt(query, args...), scanValue[string])
}

// AllTasks returns tasks with their derived state without creating a missing store.
func (s *Store) AllTasks(ctx context.Context) ([]taskWithState, error) {
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+TasksColumns+", task_states.state FROM tasks INNER JOIN task_states ON task_states.task_id = tasks.id ORDER BY tasks.created_at ASC, tasks.id ASC"), func(scan func(dest ...any) error) (taskWithState, error) {
		var actual string
		row, err := ScanTasks(func(dest ...any) error { return scan(append(dest, &actual)...) })
		if err != nil {
			return taskWithState{}, err
		}
		item, err := taskRecord(row)
		if err != nil {
			return taskWithState{}, err
		}
		for _, known := range orchd.TaskStateValues {
			if actual == string(known) {
				return taskWithState{TaskRow: item, State: known}, nil
			}
		}
		return taskWithState{}, errors.New("Malformed task row")
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// taskWithState pairs a task with its derived state.
type taskWithState struct {
	types.TaskRow
	State types.TaskState `json:"state"`
}

// DeleteSettledTasksBefore removes settled tasks whose settlement clock is older than cutoff.
func (s *Store) DeleteSettledTasksBefore(ctx context.Context, cutoff int64) (int64, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE id IN (SELECT tasks.id FROM tasks INNER JOIN task_states ON task_states.task_id = tasks.id LEFT JOIN task_cancellations ON task_cancellations.task_id = tasks.id WHERE task_states.state IN ('done','failed','cancelled') AND COALESCE(task_cancellations.cancelled_at, (SELECT MAX(task_attempts.until) FROM task_attempts WHERE task_attempts.task_id = tasks.id)) < ?)", cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// DeleteSettledTasksOf deletes settled tasks that name a gone agent.
func (s *Store) DeleteSettledTasksOf(ctx context.Context, agentID string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE (enqueued_by = ? OR scope_agent_id = ? OR scope_pack_id = ? OR id IN (SELECT task_id FROM task_attempts WHERE agent_id = ?) OR id IN (SELECT task_id FROM task_cancellations WHERE cancelled_by = ?)) AND id IN (SELECT task_id FROM task_states WHERE state IN ('done','failed','cancelled'))", agentID, agentID, agentID, agentID, agentID)
	return err
}

// AttemptsOf returns a task's attempts in since order.
func (s *Store) AttemptsOf(ctx context.Context, taskID string) ([]TaskAttemptRow, error) {
	return queryRows(ctx, s.db, stmt("SELECT "+TaskAttemptsColumns+" FROM task_attempts WHERE task_id = ? ORDER BY since ASC", taskID), func(scan func(dest ...any) error) (TaskAttemptRow, error) {
		row, err := ScanTaskAttempts(scan)
		if err != nil {
			return TaskAttemptRow{}, err
		}
		return attemptRecord(row)
	})
}

func (s *Store) intakeSpaces(ctx context.Context, packID string) ([]string, error) {
	return queryRows(ctx, s.db, stmt("SELECT space_id FROM pack_intakes WHERE pack_id = ? AND until IS NULL", packID), scanValue[string])
}

// OpenTasksInScope returns tasks a scope can still take: not cancelled, and queued or failed.
func (s *Store) OpenTasksInScope(ctx context.Context, query types.ScopeQuery) ([]types.TaskRow, error) {
	var scopeSQL string
	var scopeArgs []any
	switch {
	case query.AgentId != nil:
		root, _, err := queryRow(ctx, s.db, stmt("SELECT root_agent_id FROM agents WHERE id = ?", *query.AgentId), scanValue[sql.NullString])
		if err != nil {
			return nil, err
		}
		scopeSQL = "scope_agent_id = ?"
		scopeArgs = []any{*query.AgentId}
		if root.Valid {
			spaces, err := s.intakeSpaces(ctx, root.String)
			if err != nil {
				return nil, err
			}
			scopeSQL = "(" + scopeSQL + " OR scope_pack_id = ?"
			scopeArgs = append(scopeArgs, root.String)
			if len(spaces) > 0 {
				scopeSQL += " OR scope_space_id IN (" + placeholders(len(spaces)) + ")"
				for _, space := range spaces {
					scopeArgs = append(scopeArgs, space)
				}
			}
			scopeSQL += ")"
		}
	case query.PackId != nil:
		spaces, err := s.intakeSpaces(ctx, *query.PackId)
		if err != nil {
			return nil, err
		}
		scopeSQL = "scope_pack_id = ?"
		scopeArgs = []any{*query.PackId}
		if len(spaces) > 0 {
			scopeSQL = "(" + scopeSQL + " OR scope_space_id IN (" + placeholders(len(spaces)) + ")"
			scopeSQL += ")"
			for _, space := range spaces {
				scopeArgs = append(scopeArgs, space)
			}
		}
	case query.SpaceId != nil:
		scopeSQL = "scope_space_id = ?"
		scopeArgs = []any{*query.SpaceId}
	default:
		return nil, errors.New("task scope names no agent, pack or space")
	}
	candidates, err := queryRows(ctx, s.db, stmt("SELECT "+TasksColumns+" FROM tasks WHERE "+scopeSQL+" AND id NOT IN (SELECT task_id FROM task_cancellations)", scopeArgs...), ScanTasks)
	if err != nil {
		return nil, err
	}
	result := []types.TaskRow{}
	for _, row := range candidates {
		state, err := s.TaskState(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		if state != nil && (*state == types.TaskStateQueued || *state == types.TaskStateFailed) {
			item, err := taskRecord(row)
			if err != nil {
				return nil, err
			}
			result = append(result, item)
		}
	}
	return result, nil
}

// OpenIntake records that a pack has taken a space.
func (s *Store) OpenIntake(ctx context.Context, packID, spaceID string, since int64) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO pack_intakes (pack_id, space_id, since) VALUES (?, ?, ?)", packID, spaceID, since)
	return err
}

// CloseIntake records that a pack stopped taking a space.
func (s *Store) CloseIntake(ctx context.Context, packID, spaceID string, until int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE pack_intakes SET until = ? WHERE pack_id = ? AND space_id = ? AND until IS NULL", until, packID, spaceID)
	return err
}

// IntakesOf returns a pack's intake history ordered by opening time.
func (s *Store) IntakesOf(ctx context.Context, packID string) ([]orchd.PackIntake, error) {
	return queryRows(ctx, s.db, stmt("SELECT "+PackIntakesColumns+" FROM pack_intakes WHERE pack_id = ? ORDER BY since ASC", packID), func(scan func(dest ...any) error) (orchd.PackIntake, error) {
		row, err := ScanPackIntakes(scan)
		if err != nil {
			return orchd.PackIntake{}, err
		}
		var until *float64
		if row.Until != nil {
			value := float64(*row.Until)
			until = &value
		}
		return orchd.PackIntake{PackId: row.PackID, SpaceId: row.SpaceID, Since: float64(row.Since), Until: until}, nil
	})
}
