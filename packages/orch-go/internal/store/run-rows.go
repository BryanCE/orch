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
	var result *string
	if !run.Result.IsZero() {
		data, err := json.Marshal(run.Result)
		if err != nil {
			return err
		}
		resultText := string(data)
		result = &resultText
	}
	if err := s.QueueWrite(ctx, func(ctx context.Context, q queryer) error {
		_, err := q.Exec(ctx, stmt("INSERT INTO runs (dispatch_id, agent_key, adapter, model, space, task, state, started_at, finished_at, tokens_in, tokens_out, cache_read, cache_write, cost, turns, result, last_error) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(dispatch_id) DO UPDATE SET agent_key=excluded.agent_key, adapter=excluded.adapter, model=excluded.model, space=excluded.space, task=excluded.task, state=excluded.state, finished_at=excluded.finished_at, tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out, cache_read=excluded.cache_read, cache_write=excluded.cache_write, cost=excluded.cost, turns=excluded.turns, result=excluded.result, last_error=excluded.last_error", run.DispatchId, run.AgentKey, textColumn(run.Adapter), textColumn(run.Model), textColumn(run.Space), textColumn(run.Task), run.State, int64(run.StartedAt), nullableInt(run.FinishedAt), nullableInt(run.TokensIn), nullableInt(run.TokensOut), nullableInt(run.CacheRead), nullableInt(run.CacheWrite), run.Cost, nullableInt(run.Turns), result, textColumn(run.LastError)))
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
func nullableInt(value *float64) *int64 {
	if value == nil {
		return nil
	}
	converted := int64(*value)
	return &converted
}
func runFromRow(row RunsRow) (orchd.RunRecord, error) {
	run := orchd.RunRecord{DispatchId: row.DispatchID, AgentKey: row.AgentKey, State: row.State, StartedAt: float64(row.StartedAt), Adapter: nullText(row.Adapter), Model: nullText(row.Model), Space: nullText(row.Space), Task: nullText(row.Task), FinishedAt: floatPtr(row.FinishedAt), TokensIn: floatPtr(row.TokensIn), TokensOut: floatPtr(row.TokensOut), CacheRead: floatPtr(row.CacheRead), CacheWrite: floatPtr(row.CacheWrite), Cost: row.Cost, Turns: floatPtr(row.Turns), LastError: nullText(row.LastError)}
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

// SelectRuns returns runs newest first, for one agent ("" = every agent).
func (s *Store) SelectRuns(ctx context.Context, agentKey string, limit *int) ([]orchd.RunRecord, error) {
	query := stmt("SELECT " + RunsColumns + " FROM runs")
	if agentKey != "" {
		query = query.and(" WHERE agent_key = ?", agentKey)
	}
	query = query.and(" ORDER BY started_at DESC")
	if limit != nil {
		query = query.and(" LIMIT ?", *limit)
	}
	return queryRecords(ctx, s.db, query, ScanRuns, runFromRow)
}

// LatestResultTexts returns the newest text result for each agent in one read.
func (s *Store) LatestResultTexts(ctx context.Context) (map[string]string, error) {
	type resultRow struct {
		Key    string
		Raw    sql.Null[string]
		Latest sql.NullInt64
	}
	rows, err := queryRows(ctx, s.db, stmt("SELECT agent_key, result, MAX(started_at) FROM runs WHERE result IS NOT NULL GROUP BY agent_key"), func(scan scanRow) (resultRow, error) {
		var row resultRow
		err := scan(&row.Key, &row.Raw, &row.Latest)
		return row, err
	})
	if err != nil {
		return nil, err
	}
	result := make(map[string]string)
	for _, row := range rows {
		if row.Raw.Valid {
			var text string
			if json.Unmarshal([]byte(row.Raw.V), &text) == nil {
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
	result, err := s.db.Exec(ctx, stmt("DELETE FROM runs WHERE started_at < ?", cutoff))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// nullText is a nullable text column as a string: NULL reads as "".
func nullText(column *string) string {
	if column == nil {
		return ""
	}
	return *column
}

// textColumn is a string as a nullable text column: "" writes NULL.
func textColumn(text string) sql.NullString {
	return sql.NullString{String: text, Valid: text != ""}
}
