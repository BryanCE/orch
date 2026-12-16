package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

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
	return types.TaskRow{Id: types.TaskId(row.ID), Text: row.Text, Opts: opts, EnqueuedBy: row.EnqueuedBy, ScopeAgentId: row.ScopeAgentID, ScopePackId: row.ScopePackID, ScopeSpaceId: row.ScopeSpaceID, CreatedAt: row.CreatedAt}, nil
}

type TaskAttemptRow struct {
	orchd.TaskAttempt
	TaskID types.TaskId `json:"taskId"`
}

func attemptRecord(row TaskAttemptsRow) (TaskAttemptRow, error) {
	var outcome orchd.Optional[orchd.TaskAttemptOutcome]
	if row.Outcome.Set {
		if row.Outcome.Value != "done" && row.Outcome.Value != "failed" {
			return TaskAttemptRow{}, fmt.Errorf("Malformed task attempt row: outcome %q", row.Outcome.Value)
		}
		value := orchd.TaskAttemptOutcome(row.Outcome.Value)
		outcome = orchd.Some(value)
	}
	var result *orchd.JsonValue
	if row.Result.Set {
		parsed, err := parseTaskJSON(row.Result.Value, "task attempt")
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
	if row.Until.Set {
		until := float64(row.Until.Value)
		attempt.Until = orchd.Some(until)
	}
	return TaskAttemptRow{TaskAttempt: attempt, TaskID: types.TaskId(row.TaskID)}, nil
}

func (s *Store) taskIDsInState(ctx context.Context, state types.TaskState) ([]string, error) {
	return queryRows(ctx, s.db, stmt("SELECT task_id FROM task_states WHERE state = ?", state), scanValue[string])
}

func (s *Store) changeUnrunnable(ctx context.Context, change statement) error {
	ids, err := s.taskIDsInState(ctx, types.TaskStateUnrunnable)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errors.New("task is not unrunnable")
	}
	list := inList(ids)
	return execOne(ctx, s.db, change.and(list.text, list.args...), errors.New("task is not unrunnable"))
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
	_, err = q.Exec(ctx, stmt("INSERT INTO tasks (id, text, opts, enqueued_by, scope_agent_id, scope_pack_id, scope_space_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", input.Id, input.Text, opts, input.EnqueuedBy, nullable(input.ScopeAgentId), nullable(input.ScopePackId), nullable(input.ScopeSpaceId), input.CreatedAt))
	return err
}

// TaskChanges contains fields that may be changed on a queued task.
type TaskChanges struct {
	Text orchd.Optional[string]
	opts json.RawMessage
}

// UpdateTask changes a queued task owned by its enqueuer.
func (s *Store) UpdateTask(ctx context.Context, taskID types.TaskId, byAgentID types.AgentId, changes TaskChanges) error {
	var sets []statement
	if changes.Text.Set {
		sets = append(sets, stmt("text = ?", changes.Text.Value))
	}
	if changes.opts != nil {
		opts, err := encodeTaskJSON(changes.opts)
		if err != nil {
			return err
		}
		sets = append(sets, stmt("opts = ?", opts))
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
	set := joinStatements(sets, ", ")
	list := inList(ids)
	query := stmt("UPDATE tasks SET ").and(set.text, set.args...).and(" WHERE id = ? AND enqueued_by = ? AND id IN ", taskID, byAgentID)
	return execOne(ctx, s.db, query.and(list.text, list.args...), errors.New("task is not editable by this enqueuer"))
}

// RescopeTask re-scopes an unrunnable task to a live taker's pack.
func (s *Store) RescopeTask(ctx context.Context, taskID types.TaskId, packID types.PackId) error {
	return s.changeUnrunnable(ctx, stmt("UPDATE tasks SET scope_agent_id = NULL, scope_pack_id = ?, scope_space_id = NULL WHERE id = ? AND id IN ", packID, taskID))
}

// DeleteUnrunnableTask explicitly removes an unrunnable task.
func (s *Store) DeleteUnrunnableTask(ctx context.Context, taskID types.TaskId) (bool, error) {
	err := s.changeUnrunnable(ctx, stmt("DELETE FROM tasks WHERE id = ? AND id IN ", taskID))
	return err == nil, err
}

// InsertAttempt records a task attempt.
func (s *Store) InsertAttempt(ctx context.Context, taskID types.TaskId, agentID types.AgentId, dispatchID types.DispatchId, since int64) error {
	_, err := s.db.Exec(ctx, stmt("INSERT INTO task_attempts (task_id, since, agent_id, dispatch_id) VALUES (?, ?, ?, ?)", taskID, since, agentID, dispatchID))
	return err
}

// AttemptSettlement carries the optional result and error for a settled attempt.
type AttemptSettlement struct {
	Result json.RawMessage
	Error  orchd.Optional[string]
}

// SettleAttempt closes an open task attempt.
func (s *Store) SettleAttempt(ctx context.Context, taskID types.TaskId, since, until int64, outcome types.TaskAttemptOutcome, values AttemptSettlement) error {
	var resultText *string
	if outcome == types.TaskAttemptOutcomeDone && values.Result != nil {
		encoded, err := encodeTaskJSON(values.Result)
		if err != nil {
			return err
		}
		resultText = &encoded
	}
	var storedError orchd.Optional[string]
	if outcome == types.TaskAttemptOutcomeFailed {
		storedError = values.Error
	}
	return execOne(ctx, s.db, stmt("UPDATE task_attempts SET until = ?, outcome = ?, result = ?, error = ? WHERE task_id = ? AND since = ? AND until IS NULL", until, outcome, resultText, nullable(storedError), taskID, since), errors.New("open task attempt not found"))
}

// InsertCancellation records task cancellation.
func (s *Store) InsertCancellation(ctx context.Context, taskID types.TaskId, cancelledBy string, cancelledAt int64) error {
	_, err := s.db.Exec(ctx, stmt("INSERT INTO task_cancellations (task_id, cancelled_at, cancelled_by) VALUES (?, ?, ?)", taskID, cancelledAt, cancelledBy))
	return err
}

// TaskState returns a task's state, or nil when it has no state row.
func (s *Store) TaskState(ctx context.Context, taskID types.TaskId) (*types.TaskState, error) {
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
func (s *Store) TaskByID(ctx context.Context, taskID types.TaskId) (*types.TaskRow, error) {
	return queryRecord(ctx, s.db, stmt("SELECT "+TasksColumns+" FROM tasks WHERE id = ?", taskID), ScanTasks, taskRecord)
}

// AgentsInTaskScope returns agents currently targeted by a task's scope.
func (s *Store) AgentsInTaskScope(ctx context.Context, taskID types.TaskId) ([]string, error) {
	task, err := s.TaskByID(ctx, taskID)
	if err != nil || task == nil {
		return []string{}, err
	}
	var query statement
	switch {
	case task.ScopeAgentId.Set:
		// A direct scope is returned even if no agent row exists.
		return []string{task.ScopeAgentId.Value}, nil
	case task.ScopePackId.Set:
		query = stmt("SELECT id FROM agents WHERE root_agent_id = ?", task.ScopePackId.Value)
	case task.ScopeSpaceId.Set:
		query = stmt("SELECT DISTINCT agents.id FROM agents INNER JOIN pack_intakes ON pack_intakes.pack_id = agents.root_agent_id WHERE pack_intakes.space_id = ? AND pack_intakes.until IS NULL", task.ScopeSpaceId.Value)
	default:
		return []string{}, nil
	}
	return queryRows(ctx, s.db, query, scanValue[string])
}

// AllTasks returns tasks with their derived state without creating a missing store.
func (s *Store) AllTasks(ctx context.Context) ([]taskWithState, error) {
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+TasksColumns+", task_states.state FROM tasks INNER JOIN task_states ON task_states.task_id = tasks.id ORDER BY tasks.created_at ASC, tasks.id ASC"), func(scan scanRow) (taskWithState, error) {
		var actual string
		row, err := ScanTasks(withColumns(scan, &actual))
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
	result, err := s.db.Exec(ctx, stmt("DELETE FROM tasks WHERE id IN (SELECT tasks.id FROM tasks INNER JOIN task_states ON task_states.task_id = tasks.id LEFT JOIN task_cancellations ON task_cancellations.task_id = tasks.id WHERE task_states.state IN ('done','failed','cancelled') AND COALESCE(task_cancellations.cancelled_at, (SELECT MAX(task_attempts.until) FROM task_attempts WHERE task_attempts.task_id = tasks.id)) < ?)", cutoff))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// DeleteSettledTasksOf deletes settled tasks that name a gone agent.
func (s *Store) DeleteSettledTasksOf(ctx context.Context, agentID types.AgentId) error {
	_, err := s.db.Exec(ctx, stmt("DELETE FROM tasks WHERE (enqueued_by = ? OR scope_agent_id = ? OR scope_pack_id = ? OR id IN (SELECT task_id FROM task_attempts WHERE agent_id = ?) OR id IN (SELECT task_id FROM task_cancellations WHERE cancelled_by = ?)) AND id IN (SELECT task_id FROM task_states WHERE state IN ('done','failed','cancelled'))", agentID, agentID, agentID, agentID, agentID))
	return err
}

// AttemptsOf returns a task's attempts in since order.
func (s *Store) AttemptsOf(ctx context.Context, taskID types.TaskId) ([]TaskAttemptRow, error) {
	return queryRows(ctx, s.db, stmt("SELECT "+TaskAttemptsColumns+" FROM task_attempts WHERE task_id = ? ORDER BY since ASC", taskID), func(scan scanRow) (TaskAttemptRow, error) {
		row, err := ScanTaskAttempts(scan)
		if err != nil {
			return TaskAttemptRow{}, err
		}
		return attemptRecord(row)
	})
}

func (s *Store) intakeSpaces(ctx context.Context, packID types.PackId) ([]string, error) {
	return queryRows(ctx, s.db, stmt("SELECT space_id FROM pack_intakes WHERE pack_id = ? AND until IS NULL", packID), scanValue[string])
}

// anyOf is the conditions joined with OR, in parentheses. A condition with no text is left out.
func anyOf(conditions ...statement) statement {
	var present []statement
	for _, condition := range conditions {
		if condition.text != "" {
			present = append(present, condition)
		}
	}
	joined := joinStatements(present, " OR ")
	return stmt("(").and(joined.text, joined.args...).and(")")
}

// spaceScope matches a task scoped to any of spaces. It is empty when there are none.
func spaceScope(spaces []string) statement {
	if len(spaces) == 0 {
		return statement{}
	}
	list := inList(spaces)
	return stmt("scope_space_id IN ").and(list.text, list.args...)
}

// buildTaskScope returns the condition matching tasks scoped to the agent, pack or space in query.
func (s *Store) buildTaskScope(ctx context.Context, query types.ScopeQuery) (statement, error) {
	switch {
	case query.AgentId.Set:
		root, _, err := queryRow(ctx, s.db, stmt("SELECT root_agent_id FROM agents WHERE id = ?", query.AgentId.Value), scanValue[sql.NullString])
		if err != nil {
			return statement{}, err
		}
		scope := stmt("scope_agent_id = ?", query.AgentId.Value)
		if root.Valid {
			spaces, err := s.intakeSpaces(ctx, types.PackId(root.String))
			if err != nil {
				return statement{}, err
			}
			scope = anyOf(scope, stmt("scope_pack_id = ?", root.String), spaceScope(spaces))
		}
		return scope, nil
	case query.PackId.Set:
		spaces, err := s.intakeSpaces(ctx, types.PackId(query.PackId.Value))
		if err != nil {
			return statement{}, err
		}
		return anyOf(stmt("scope_pack_id = ?", query.PackId.Value), spaceScope(spaces)), nil
	case query.SpaceId.Set:
		return stmt("scope_space_id = ?", query.SpaceId.Value), nil
	default:
		return statement{}, errors.New("task scope names no agent, pack or space")
	}
}

// OpenTasksInScope returns tasks a scope can still take: not cancelled, and queued or failed.
func (s *Store) OpenTasksInScope(ctx context.Context, query types.ScopeQuery) ([]types.TaskRow, error) {
	scope, err := s.buildTaskScope(ctx, query)
	if err != nil {
		return nil, err
	}
	candidates, err := queryRows(ctx, s.db, stmt("SELECT "+TasksColumns+" FROM tasks WHERE ").and(scope.text, scope.args...).and(" AND id NOT IN (SELECT task_id FROM task_cancellations)"), ScanTasks)
	if err != nil {
		return nil, err
	}
	result := []types.TaskRow{}
	for _, row := range candidates {
		state, err := s.TaskState(ctx, types.TaskId(row.ID))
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
func (s *Store) OpenIntake(ctx context.Context, packID types.PackId, spaceID types.SpaceId, since int64) error {
	_, err := s.db.Exec(ctx, stmt("INSERT INTO pack_intakes (pack_id, space_id, since) VALUES (?, ?, ?)", packID, spaceID, since))
	return err
}

// CloseIntake records that a pack stopped taking a space.
func (s *Store) CloseIntake(ctx context.Context, packID types.PackId, spaceID types.SpaceId, until int64) error {
	_, err := s.db.Exec(ctx, stmt("UPDATE pack_intakes SET until = ? WHERE pack_id = ? AND space_id = ? AND until IS NULL", until, packID, spaceID))
	return err
}

// IntakesOf returns a pack's intake history ordered by opening time.
func (s *Store) IntakesOf(ctx context.Context, packID types.PackId) ([]orchd.PackIntake, error) {
	return queryRows(ctx, s.db, stmt("SELECT "+PackIntakesColumns+" FROM pack_intakes WHERE pack_id = ? ORDER BY since ASC", packID), func(scan scanRow) (orchd.PackIntake, error) {
		row, err := ScanPackIntakes(scan)
		if err != nil {
			return orchd.PackIntake{}, err
		}
		var until orchd.Optional[float64]
		if row.Until.Set {
			value := float64(row.Until.Value)
			until = orchd.Some(value)
		}
		return orchd.PackIntake{PackId: row.PackID, SpaceId: row.SpaceID, Since: float64(row.Since), Until: until}, nil
	})
}
