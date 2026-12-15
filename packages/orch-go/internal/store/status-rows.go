package store

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// SelectAgentStatus returns one agent's latest status row.
func (s *Store) SelectAgentStatus(ctx context.Context, agentID string) (*orchd.AgentStatusRow, error) {
	return agentRecord(ctx, s.db, stmt("SELECT "+AgentStatusColumns+" FROM agent_status WHERE agent_id = ? LIMIT 1", agentID), ScanAgentStatus, func(row AgentStatusRow) (orchd.AgentStatusRow, error) {
		return *statusRecord(row), nil
	})
}

// SelectAgentStatuses returns all latest status rows, ordered by agent id.
func (s *Store) SelectAgentStatuses(ctx context.Context) ([]orchd.AgentStatusRow, error) {
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+AgentStatusColumns+" FROM agent_status ORDER BY agent_id ASC"), ScanAgentStatus)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.AgentStatusRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, *statusRecord(row))
	}
	return result, nil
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
	var old *orchd.AgentStatusRow
	if previous != nil {
		old = previous
	}
	// Each field is left out, null or a value: left out keeps the stored one, null clears it.
	modelProvider := orchd.PatchPart(patch.Model, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.ModelProvider }), func(m orchd.ModelRef) string { return m.Provider })
	modelID := orchd.PatchPart(patch.Model, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.ModelId }), func(m orchd.ModelRef) string { return m.Id })
	tokensIn := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.TokensIn }), func(t orchd.ReportedTokens) float64 { return t.Input })
	tokensOut := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.TokensOut }), func(t orchd.ReportedTokens) float64 { return t.Output })
	cacheRead := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.CacheRead }), func(t orchd.ReportedTokens) float64 { return t.CacheRead })
	cacheWrite := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.CacheWrite }), func(t orchd.ReportedTokens) float64 { return t.CacheWrite })
	oldContextPercent := oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.ContextPercent })
	contextTokens := orchd.PatchPart(patch.Context, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.ContextTokens }), func(c orchd.ContextUse) float64 { return c.Tokens })
	contextPercent := oldContextPercent
	if use, set := patch.Context.Value(); set {
		contextPercent = use.Percent.Apply(oldContextPercent)
	} else if patch.Context.IsReset() {
		contextPercent = nil
	}
	filesTouched := oldString(old, func(r *orchd.AgentStatusRow) *string { return r.FilesTouched })
	if files, set := patch.FilesTouched.Value(); set {
		data, err := json.Marshal(files)
		if err != nil {
			return nil, err
		}
		value := string(data)
		filesTouched = &value
	} else if patch.FilesTouched.IsReset() {
		filesTouched = nil
	}
	row := AgentStatusRow{AgentID: agentID, State: state, LastError: patch.LastError.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.LastError })), ModelProvider: modelProvider, ModelID: modelID, Thinking: patch.Thinking.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Thinking })), Task: patch.Task.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Task })), DispatchID: patch.DispatchId.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.DispatchId })), LastText: patch.LastText.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.LastText })), CurrentFile: patch.CurrentFile.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.CurrentFile })), FilesTouched: filesTouched, TokensIn: floatInt(tokensIn), TokensOut: floatInt(tokensOut), CacheRead: floatInt(cacheRead), CacheWrite: floatInt(cacheWrite), Cost: patch.Cost.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.Cost })), ContextTokens: floatInt(contextTokens), ContextPercent: contextPercent, Turns: floatInt(patch.Turns.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.Turns }))), SessionPath: patch.SessionPath.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.SessionPath })), SessionID: patch.SessionId.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.SessionId })), Project: patch.Project.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Project })), ExtensionHash: patch.ExtensionHash.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.ExtensionHash })), StartedAt: floatInt(patch.StartedAt.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.StartedAt }))), FinishedAt: floatInt(patch.FinishedAt.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.FinishedAt }))), UpdatedAt: int64(now), BlockedMessage: patch.BlockedMessage.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.BlockedMessage }))}
	if err := s.QueueWrite(ctx, func(ctx context.Context, q queryer) error {
		_, err := q.ExecContext(ctx, "INSERT INTO agent_status ("+AgentStatusColumns+") VALUES ("+placeholders(27)+") ON CONFLICT(agent_id) DO UPDATE SET state=excluded.state, last_error=excluded.last_error, model_provider=excluded.model_provider, model_id=excluded.model_id, thinking=excluded.thinking, task=excluded.task, dispatch_id=excluded.dispatch_id, last_text=excluded.last_text, current_file=excluded.current_file, files_touched=excluded.files_touched, tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out, cache_read=excluded.cache_read, cache_write=excluded.cache_write, cost=excluded.cost, context_tokens=excluded.context_tokens, context_percent=excluded.context_percent, turns=excluded.turns, session_path=excluded.session_path, session_id=excluded.session_id, project=excluded.project, extension_hash=excluded.extension_hash, started_at=excluded.started_at, finished_at=excluded.finished_at, updated_at=excluded.updated_at, blocked_message=excluded.blocked_message", row.AgentID, row.State, row.LastError, row.ModelProvider, row.ModelID, row.Thinking, row.Task, row.DispatchID, row.LastText, row.CurrentFile, row.FilesTouched, row.TokensIn, row.TokensOut, row.CacheRead, row.CacheWrite, row.Cost, row.ContextTokens, row.ContextPercent, row.Turns, row.SessionPath, row.SessionID, row.Project, row.ExtensionHash, row.StartedAt, row.FinishedAt, row.UpdatedAt, row.BlockedMessage)
		return err
	}); err != nil {
		return nil, err
	}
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
