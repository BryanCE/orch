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
	if !run.Result.IsZero() {
		data, err := json.Marshal(run.Result)
		if err != nil {
			return err
		}
		result = string(data)
	}
	if err := s.QueueWrite(ctx, func(ctx context.Context, q queryer) error {
		_, err := q.ExecContext(ctx, "INSERT INTO runs (dispatch_id, agent_key, adapter, model, space, task, state, started_at, finished_at, tokens_in, tokens_out, cache_read, cache_write, cost, turns, result, last_error) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(dispatch_id) DO UPDATE SET agent_key=excluded.agent_key, adapter=excluded.adapter, model=excluded.model, space=excluded.space, task=excluded.task, state=excluded.state, finished_at=excluded.finished_at, tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out, cache_read=excluded.cache_read, cache_write=excluded.cache_write, cost=excluded.cost, turns=excluded.turns, result=excluded.result, last_error=excluded.last_error", run.DispatchId, run.AgentKey, run.Adapter, run.Model, run.Space, run.Task, run.State, int64(run.StartedAt), nullableInt(run.FinishedAt), nullableInt(run.TokensIn), nullableInt(run.TokensOut), nullableInt(run.CacheRead), nullableInt(run.CacheWrite), run.Cost, nullableInt(run.Turns), result, run.LastError)
		return err
	}); err != nil {
		return err
	}
	return s.afterUnit(ctx, func(context.Context) error {
		s.runMu.Lock()
		listeners := append([]func(*Store, orchd.RunRecord){}, s.runListeners...)
		s.runMu.Unlock()
		for _, listener := range listeners {
			listener(s, run)
		}
		return nil
	})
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
		run.Result = orchd.PatchSet(value)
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
	return queryRecords(ctx, s.db, stmt(query, args...), ScanRuns, runFromRow)
}

// LatestResultTexts returns the newest text result for each agent in one read.
func (s *Store) LatestResultTexts(ctx context.Context) (map[string]string, error) {
	type resultRow struct {
		Key    string
		Raw    *string
		Latest sql.NullInt64
	}
	rows, err := queryRows(ctx, s.db, stmt("SELECT agent_key, result, MAX(started_at) FROM runs WHERE result IS NOT NULL GROUP BY agent_key"), func(scan func(dest ...any) error) (resultRow, error) {
		var row resultRow
		err := scan(&row.Key, &row.Raw, &row.Latest)
		return row, err
	})
	if err != nil {
		return nil, err
	}
	result := make(map[string]string)
	for _, row := range rows {
		if row.Raw != nil {
			var text string
			if json.Unmarshal([]byte(*row.Raw), &text) == nil {
				result[row.Key] = text
			}
		}
	}
	return result, nil
}

// SettledDispatchIds returns dispatch ids whose runs carry a result.
func (s *Store) SettledDispatchIds(ctx context.Context) (map[string]struct{}, error) {
	ids, err := queryRows(ctx, s.db, stmt("SELECT dispatch_id FROM runs WHERE result IS NOT NULL"), scanValue[string])
	if err != nil {
		return nil, err
	}
	result := make(map[string]struct{})
	for _, id := range ids {
		result[id] = struct{}{}
	}
	return result, nil
}

// SelectRun returns the one run named by a dispatch id.
func (s *Store) SelectRun(ctx context.Context, dispatchID string) (*orchd.RunRecord, error) {
	return queryRecord(ctx, s.db, stmt("SELECT "+RunsColumns+" FROM runs WHERE dispatch_id = ? LIMIT 1", dispatchID), ScanRuns, runFromRow)
}

// DeleteRunsBefore removes runs started before cutoff.
func (s *Store) DeleteRunsBefore(ctx context.Context, cutoff float64) (int64, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM runs WHERE started_at < ?", cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
