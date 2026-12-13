package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// OnRunUpserted registers a listener called whenever a run is recorded.
func (s *Store) OnRunUpserted(listener func(*Store, orchd.RunRecord)) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	s.runListeners = append(s.runListeners, listener)
}

// UpsertRun records one observation of a dispatch, leaving its original start time unchanged.
func (s *Store) UpsertRun(ctx context.Context, run orchd.RunRecord) error {
	result := any(nil)
	if run.Result != nil {
		data, err := json.Marshal(run.Result)
		if err != nil {
			return err
		}
		result = string(data)
	}
	s.QueueWrite(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO runs (dispatch_id, agent_key, adapter, model, space, task, state, started_at, finished_at, tokens_in, tokens_out, cache_read, cache_write, cost, turns, result, last_error) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(dispatch_id) DO UPDATE SET agent_key=excluded.agent_key, adapter=excluded.adapter, model=excluded.model, space=excluded.space, task=excluded.task, state=excluded.state, finished_at=excluded.finished_at, tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out, cache_read=excluded.cache_read, cache_write=excluded.cache_write, cost=excluded.cost, turns=excluded.turns, result=excluded.result, last_error=excluded.last_error", run.DispatchId, run.AgentKey, run.Adapter, run.Model, run.Space, run.Task, run.State, int64(run.StartedAt), nullableInt(run.FinishedAt), nullableInt(run.TokensIn), nullableInt(run.TokensOut), nullableInt(run.CacheRead), nullableInt(run.CacheWrite), run.Cost, nullableInt(run.Turns), result, run.LastError)
		return err
	})
	s.runMu.Lock()
	listeners := append([]func(*Store, orchd.RunRecord){}, s.runListeners...)
	s.runMu.Unlock()
	for _, listener := range listeners {
		listener(s, run)
	}
	return nil
}
func nullableInt(value *float64) any {
	if value == nil {
		return nil
	}
	return int64(*value)
}
func runFromRow(row RunsRow) (orchd.RunRecord, error) {
	run := orchd.RunRecord{DispatchId: row.DispatchID, AgentKey: row.AgentKey, State: row.State, StartedAt: float64(row.StartedAt), Adapter: row.Adapter, Model: row.Model, Space: row.Space, Task: row.Task, FinishedAt: floatPtr(row.FinishedAt), TokensIn: floatPtr(row.TokensIn), TokensOut: floatPtr(row.TokensOut), CacheRead: floatPtr(row.CacheRead), CacheWrite: floatPtr(row.CacheWrite), Cost: row.Cost, Turns: floatPtr(row.Turns), LastError: row.LastError}
	if row.Result != nil {
		var value orchd.JsonValue
		if err := json.Unmarshal([]byte(*row.Result), &value); err != nil {
			return run, fmt.Errorf("invalid run result for %s: %w", row.DispatchID, err)
		}
		run.Result = &value
	}
	return run, nil
}
func floatPtr(value *int64) *float64 {
	if value == nil {
		return nil
	}
	converted := float64(*value)
	return &converted
}

// SelectRuns returns runs newest first, for one agent or for every agent.
func (s *Store) SelectRuns(ctx context.Context, agentKey *string, limit *int) ([]orchd.RunRecord, error) {
	query := "SELECT " + RunsColumns + " FROM runs"
	args := []any{}
	if agentKey != nil {
		query += " WHERE agent_key = ?"
		args = append(args, *agentKey)
	}
	query += " ORDER BY started_at DESC"
	if limit != nil {
		query += " LIMIT ?"
		args = append(args, *limit)
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]orchd.RunRecord, 0)
	for rows.Next() {
		row, err := ScanRuns(rows.Scan)
		if err != nil {
			return nil, err
		}
		run, err := runFromRow(row)
		if err != nil {
			return nil, err
		}
		result = append(result, run)
	}
	return result, rows.Err()
}

// LatestResultTexts returns the newest text result for each agent in one read.
func (s *Store) LatestResultTexts(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT agent_key, result, MAX(started_at) FROM runs WHERE result IS NOT NULL GROUP BY agent_key")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]string)
	for rows.Next() {
		var key string
		var raw *string
		var latest sql.NullInt64
		if err := rows.Scan(&key, &raw, &latest); err != nil {
			return nil, err
		}
		if raw != nil {
			var text string
			if json.Unmarshal([]byte(*raw), &text) == nil {
				result[key] = text
			}
		}
	}
	return result, rows.Err()
}

// SettledDispatchIds returns dispatch ids whose runs carry a result.
func (s *Store) SettledDispatchIds(ctx context.Context) (map[string]struct{}, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT dispatch_id FROM runs WHERE result IS NOT NULL")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]struct{})
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result[id] = struct{}{}
	}
	return result, rows.Err()
}

// SelectRun returns the one run named by a dispatch id.
func (s *Store) SelectRun(ctx context.Context, dispatchID string) (*orchd.RunRecord, error) {
	row, err := ScanRuns(s.db.QueryRowContext(ctx, "SELECT "+RunsColumns+" FROM runs WHERE dispatch_id = ? LIMIT 1", dispatchID).Scan)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	run, err := runFromRow(row)
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// DeleteRunsBefore removes runs started before cutoff.
func (s *Store) DeleteRunsBefore(ctx context.Context, cutoff float64) (int64, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM runs WHERE started_at < ?", cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
