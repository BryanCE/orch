package store

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// SelectAgentStatus returns one agent's latest status row.
func (s *Store) SelectAgentStatus(ctx context.Context, agentID string) (*orchd.AgentStatusRow, error) {
	row, err := ScanAgentStatus(s.db.QueryRowContext(ctx, "SELECT "+AgentStatusColumns+" FROM agent_status WHERE agent_id = ? LIMIT 1", agentID).Scan)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return statusRecord(row), nil
}

// SelectAgentStatuses returns all latest status rows, ordered by agent id.
func (s *Store) SelectAgentStatuses(ctx context.Context) ([]orchd.AgentStatusRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+AgentStatusColumns+" FROM agent_status ORDER BY agent_id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]orchd.AgentStatusRow, 0)
	for rows.Next() {
		row, err := ScanAgentStatus(rows.Scan)
		if err != nil {
			return nil, err
		}
		result = append(result, *statusRecord(row))
	}
	return result, rows.Err()
}

func statusRecord(row AgentStatusRow) *orchd.AgentStatusRow {
	return &orchd.AgentStatusRow{AgentId: row.AgentID, State: row.State, LastError: row.LastError, ModelProvider: row.ModelProvider, ModelId: row.ModelID, Thinking: row.Thinking, Task: row.Task, DispatchId: row.DispatchID, LastText: row.LastText, CurrentFile: row.CurrentFile, FilesTouched: row.FilesTouched, TokensIn: intFloat(row.TokensIn), TokensOut: intFloat(row.TokensOut), CacheRead: intFloat(row.CacheRead), CacheWrite: intFloat(row.CacheWrite), Cost: row.Cost, ContextTokens: intFloat(row.ContextTokens), ContextPercent: row.ContextPercent, Turns: intFloat(row.Turns), SessionPath: row.SessionPath, SessionId: row.SessionID, Project: row.Project, ExtensionHash: row.ExtensionHash, StartedAt: intFloat(row.StartedAt), FinishedAt: intFloat(row.FinishedAt), UpdatedAt: float64(row.UpdatedAt), BlockedMessage: row.BlockedMessage}
}
func intFloat(value *int64) *float64 {
	if value == nil {
		return nil
	}
	converted := float64(*value)
	return &converted
}
func floatInt(value *float64) *int64 {
	if value == nil {
		return nil
	}
	converted := int64(*value)
	return &converted
}

// MergeAgentStatus applies a status patch, writes the row, and returns the merged status.
func (s *Store) MergeAgentStatus(ctx context.Context, agentID string, previous *orchd.AgentStatusRow, patch orchd.StatusPatch, now float64) (*orchd.AgentStatusRow, error) {
	state := "idle"
	if previous != nil {
		state = previous.State
	}
	if patch.State != nil {
		state = string(*patch.State)
	}
	var modelProvider, modelID *string
	if patch.Model != nil {
		modelProvider = &patch.Model.Provider
		modelID = &patch.Model.Id
	} else if previous != nil {
		modelProvider, modelID = previous.ModelProvider, previous.ModelId
	}
	var tokensIn, tokensOut, cacheRead, cacheWrite *float64
	if patch.Tokens != nil {
		tokensIn, tokensOut, cacheRead, cacheWrite = &patch.Tokens.Input, &patch.Tokens.Output, &patch.Tokens.CacheRead, &patch.Tokens.CacheWrite
	} else if previous != nil {
		tokensIn, tokensOut, cacheRead, cacheWrite = previous.TokensIn, previous.TokensOut, previous.CacheRead, previous.CacheWrite
	}
	var contextTokens, contextPercent *float64
	if patch.Context != nil {
		contextTokens = &patch.Context.Tokens
		contextPercent = patch.Context.Percent
		if contextPercent == nil && previous != nil {
			contextPercent = previous.ContextPercent
		}
	} else if previous != nil {
		contextTokens, contextPercent = previous.ContextTokens, previous.ContextPercent
	}
	var filesTouched *string
	if patch.FilesTouched != nil {
		data, err := json.Marshal(*patch.FilesTouched)
		if err != nil {
			return nil, err
		}
		value := string(data)
		filesTouched = &value
	} else if previous != nil {
		filesTouched = previous.FilesTouched
	}
	p := func(value, old *string) *string {
		if value != nil {
			return value
		}
		return old
	}
	f := func(value, old *float64) *float64 {
		if value != nil {
			return value
		}
		return old
	}
	var old *orchd.AgentStatusRow
	if previous != nil {
		old = previous
	}
	row := AgentStatusRow{AgentID: agentID, State: state, LastError: p(patch.LastError, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.LastError })), ModelProvider: modelProvider, ModelID: modelID, Thinking: p(patch.Thinking, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Thinking })), Task: p(patch.Task, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Task })), DispatchID: p(patch.DispatchId, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.DispatchId })), LastText: p(patch.LastText, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.LastText })), CurrentFile: p(patch.CurrentFile, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.CurrentFile })), FilesTouched: filesTouched, TokensIn: floatInt(tokensIn), TokensOut: floatInt(tokensOut), CacheRead: floatInt(cacheRead), CacheWrite: floatInt(cacheWrite), Cost: f(patch.Cost, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.Cost })), ContextTokens: floatInt(contextTokens), ContextPercent: contextPercent, Turns: floatInt(f(patch.Turns, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.Turns }))), SessionPath: p(patch.SessionPath, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.SessionPath })), SessionID: p(patch.SessionId, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.SessionId })), Project: p(patch.Project, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Project })), ExtensionHash: p(patch.ExtensionHash, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.ExtensionHash })), StartedAt: floatInt(f(patch.StartedAt, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.StartedAt }))), FinishedAt: floatInt(f(patch.FinishedAt, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.FinishedAt }))), UpdatedAt: int64(now), BlockedMessage: p(patch.BlockedMessage, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.BlockedMessage }))}
	s.QueueWrite(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO agent_status ("+AgentStatusColumns+") VALUES ("+placeholders(27)+") ON CONFLICT(agent_id) DO UPDATE SET state=excluded.state, last_error=excluded.last_error, model_provider=excluded.model_provider, model_id=excluded.model_id, thinking=excluded.thinking, task=excluded.task, dispatch_id=excluded.dispatch_id, last_text=excluded.last_text, current_file=excluded.current_file, files_touched=excluded.files_touched, tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out, cache_read=excluded.cache_read, cache_write=excluded.cache_write, cost=excluded.cost, context_tokens=excluded.context_tokens, context_percent=excluded.context_percent, turns=excluded.turns, session_path=excluded.session_path, session_id=excluded.session_id, project=excluded.project, extension_hash=excluded.extension_hash, started_at=excluded.started_at, finished_at=excluded.finished_at, updated_at=excluded.updated_at, blocked_message=excluded.blocked_message", row.AgentID, row.State, row.LastError, row.ModelProvider, row.ModelID, row.Thinking, row.Task, row.DispatchID, row.LastText, row.CurrentFile, row.FilesTouched, row.TokensIn, row.TokensOut, row.CacheRead, row.CacheWrite, row.Cost, row.ContextTokens, row.ContextPercent, row.Turns, row.SessionPath, row.SessionID, row.Project, row.ExtensionHash, row.StartedAt, row.FinishedAt, row.UpdatedAt, row.BlockedMessage)
		return err
	})
	return statusRecord(row), nil
}
func oldString(row *orchd.AgentStatusRow, get func(*orchd.AgentStatusRow) *string) *string {
	if row == nil {
		return nil
	}
	return get(row)
}
func oldFloat(row *orchd.AgentStatusRow, get func(*orchd.AgentStatusRow) *float64) *float64 {
	if row == nil {
		return nil
	}
	return get(row)
}

// FilesTouchedOf decodes the stored file list, returning an empty list for invalid JSON or shape.
func FilesTouchedOf(row orchd.AgentStatusRow) []string {
	if row.FilesTouched == nil {
		return []string{}
	}
	var files []string
	if json.Unmarshal([]byte(*row.FilesTouched), &files) != nil || files == nil {
		return []string{}
	}
	return files
}
