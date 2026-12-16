package store

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// SelectAgentStatus returns one agent's latest status row.
func (s *Store) SelectAgentStatus(ctx context.Context, agentID string) (*orchd.AgentStatusRow, error) {
	return queryRecord(ctx, s.db, stmt("SELECT "+AgentStatusColumns+" FROM agent_status WHERE agent_id = ? LIMIT 1", agentID), ScanAgentStatus, func(row AgentStatusRow) (orchd.AgentStatusRow, error) {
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
	return &orchd.AgentStatusRow{AgentId: row.AgentID, State: row.State, LastError: row.LastError, ModelProvider: row.ModelProvider, ModelId: row.ModelID, Thinking: row.Thinking, Task: row.Task, DispatchId: row.DispatchID, LastText: row.LastText, CurrentFile: row.CurrentFile, FilesTouched: row.FilesTouched, TokensIn: floatColumn(row.TokensIn), TokensOut: floatColumn(row.TokensOut), CacheRead: floatColumn(row.CacheRead), CacheWrite: floatColumn(row.CacheWrite), Cost: row.Cost, ContextTokens: floatColumn(row.ContextTokens), ContextPercent: row.ContextPercent, Turns: floatColumn(row.Turns), SessionPath: row.SessionPath, SessionId: row.SessionID, Project: row.Project, ExtensionHash: row.ExtensionHash, StartedAt: floatColumn(row.StartedAt), FinishedAt: floatColumn(row.FinishedAt), UpdatedAt: float64(row.UpdatedAt), BlockedMessage: row.BlockedMessage}
}
func floatInt(value *float64) orchd.Optional[int64] {
	if value == nil {
		return orchd.Optional[int64]{}
	}
	converted := int64(*value)
	return orchd.Some(converted)
}

// MergeAgentStatus applies a status patch, writes the row, and returns the merged status.
func (s *Store) MergeAgentStatus(ctx context.Context, agentID string, previous *orchd.AgentStatusRow, patch orchd.StatusPatch, now float64) (*orchd.AgentStatusRow, error) {
	state := "idle"
	if previous != nil {
		state = previous.State
	}
	if patch.State != "" {
		state = string(patch.State)
	}
	var old *orchd.AgentStatusRow
	if previous != nil {
		old = previous
	}
	// Each field is left out, null or a value: left out keeps the stored one, null clears it.
	modelProvider := orchd.OfPointer(orchd.PatchPart(patch.Model, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.ModelProvider.Pointer() }).Pointer(), func(m orchd.ModelRef) string { return m.Provider }))
	modelID := orchd.OfPointer(orchd.PatchPart(patch.Model, oldString(old, func(r *orchd.AgentStatusRow) *string { return r.ModelId.Pointer() }).Pointer(), func(m orchd.ModelRef) string { return m.Id }))
	tokensIn := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.TokensIn.Pointer() }).Pointer(), func(t orchd.ReportedTokens) float64 { return t.Input })
	tokensOut := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.TokensOut.Pointer() }).Pointer(), func(t orchd.ReportedTokens) float64 { return t.Output })
	cacheRead := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.CacheRead.Pointer() }).Pointer(), func(t orchd.ReportedTokens) float64 { return t.CacheRead })
	cacheWrite := orchd.PatchPart(patch.Tokens, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.CacheWrite.Pointer() }).Pointer(), func(t orchd.ReportedTokens) float64 { return t.CacheWrite })
	oldContextPercent := oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.ContextPercent.Pointer() })
	contextTokens := orchd.PatchPart(patch.Context, oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.ContextTokens.Pointer() }).Pointer(), func(c orchd.ContextUse) float64 { return c.Tokens })
	contextPercent := oldContextPercent
	if use, set := patch.Context.Value(); set {
		contextPercent = orchd.OfPointer(use.Percent.Apply(oldContextPercent.Pointer()))
	} else if patch.Context.IsReset() {
		contextPercent = orchd.Optional[float64]{}
	}
	filesTouched := oldString(old, func(r *orchd.AgentStatusRow) *string { return r.FilesTouched.Pointer() })
	if files, set := patch.FilesTouched.Value(); set {
		data, err := json.Marshal(files)
		if err != nil {
			return nil, err
		}
		value := string(data)
		filesTouched = orchd.Some(value)
	} else if patch.FilesTouched.IsReset() {
		filesTouched = orchd.Optional[string]{}
	}
	row := AgentStatusRow{AgentID: agentID, State: state, LastError: orchd.OfPointer(patch.LastError.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.LastError.Pointer() }).Pointer())), ModelProvider: modelProvider, ModelID: modelID, Thinking: orchd.OfPointer(patch.Thinking.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Thinking.Pointer() }).Pointer())), Task: orchd.OfPointer(patch.Task.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Task.Pointer() }).Pointer())), DispatchID: orchd.OfPointer(patch.DispatchId.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.DispatchId.Pointer() }).Pointer())), LastText: orchd.OfPointer(patch.LastText.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.LastText.Pointer() }).Pointer())), CurrentFile: orchd.OfPointer(patch.CurrentFile.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.CurrentFile.Pointer() }).Pointer())), FilesTouched: filesTouched, TokensIn: floatInt(tokensIn), TokensOut: floatInt(tokensOut), CacheRead: floatInt(cacheRead), CacheWrite: floatInt(cacheWrite), Cost: orchd.OfPointer(patch.Cost.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.Cost.Pointer() }).Pointer())), ContextTokens: floatInt(contextTokens), ContextPercent: contextPercent, Turns: floatInt(patch.Turns.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.Turns.Pointer() }).Pointer())), SessionPath: orchd.OfPointer(patch.SessionPath.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.SessionPath.Pointer() }).Pointer())), SessionID: orchd.OfPointer(patch.SessionId.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.SessionId.Pointer() }).Pointer())), Project: orchd.OfPointer(patch.Project.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.Project.Pointer() }).Pointer())), ExtensionHash: orchd.OfPointer(patch.ExtensionHash.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.ExtensionHash.Pointer() }).Pointer())), StartedAt: floatInt(patch.StartedAt.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.StartedAt.Pointer() }).Pointer())), FinishedAt: floatInt(patch.FinishedAt.Apply(oldFloat(old, func(r *orchd.AgentStatusRow) *float64 { return r.FinishedAt.Pointer() }).Pointer())), UpdatedAt: int64(now), BlockedMessage: orchd.OfPointer(patch.BlockedMessage.Apply(oldString(old, func(r *orchd.AgentStatusRow) *string { return r.BlockedMessage.Pointer() }).Pointer()))}
	if err := s.QueueWrite(ctx, func(ctx context.Context, q queryer) error {
		_, err := q.Exec(ctx, stmt("INSERT INTO agent_status ("+AgentStatusColumns+") VALUES ("+placeholders(27)+") ON CONFLICT(agent_id) DO UPDATE SET state=excluded.state, last_error=excluded.last_error, model_provider=excluded.model_provider, model_id=excluded.model_id, thinking=excluded.thinking, task=excluded.task, dispatch_id=excluded.dispatch_id, last_text=excluded.last_text, current_file=excluded.current_file, files_touched=excluded.files_touched, tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out, cache_read=excluded.cache_read, cache_write=excluded.cache_write, cost=excluded.cost, context_tokens=excluded.context_tokens, context_percent=excluded.context_percent, turns=excluded.turns, session_path=excluded.session_path, session_id=excluded.session_id, project=excluded.project, extension_hash=excluded.extension_hash, started_at=excluded.started_at, finished_at=excluded.finished_at, updated_at=excluded.updated_at, blocked_message=excluded.blocked_message", row.AgentID, row.State, nullable(row.LastError), nullable(row.ModelProvider), nullable(row.ModelID), nullable(row.Thinking), nullable(row.Task), nullable(row.DispatchID), nullable(row.LastText), nullable(row.CurrentFile), nullable(row.FilesTouched), nullable(row.TokensIn), nullable(row.TokensOut), nullable(row.CacheRead), nullable(row.CacheWrite), nullable(row.Cost), nullable(row.ContextTokens), nullable(row.ContextPercent), nullable(row.Turns), nullable(row.SessionPath), nullable(row.SessionID), nullable(row.Project), nullable(row.ExtensionHash), nullable(row.StartedAt), nullable(row.FinishedAt), row.UpdatedAt, nullable(row.BlockedMessage)))
		return err
	}); err != nil {
		return nil, err
	}
	return statusRecord(row), nil
}
func oldString(row *orchd.AgentStatusRow, get func(*orchd.AgentStatusRow) *string) orchd.Optional[string] {
	if row == nil {
		return orchd.Optional[string]{}
	}
	return orchd.OfPointer(get(row))
}
func oldFloat(row *orchd.AgentStatusRow, get func(*orchd.AgentStatusRow) *float64) orchd.Optional[float64] {
	if row == nil {
		return orchd.Optional[float64]{}
	}
	return orchd.OfPointer(get(row))
}

// FilesTouchedOf decodes the stored file list, returning an empty list for invalid JSON or shape.
func FilesTouchedOf(row orchd.AgentStatusRow) []string {
	if !row.FilesTouched.Set {
		return []string{}
	}
	var files []string
	if json.Unmarshal([]byte(row.FilesTouched.Value), &files) != nil || files == nil {
		return []string{}
	}
	return files
}
