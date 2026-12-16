package store

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SelectAgentStatus returns one agent's latest status row.
func (s *Store) SelectAgentStatus(ctx context.Context, agentID types.AgentId) (*orchd.AgentStatusRow, error) {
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

// floatInt is a number of the protocol as the integer its column holds.
func floatInt(value orchd.Optional[float64]) orchd.Optional[int64] {
	return orchd.Maybe(int64(value.Value), value.Set)
}

// MergeAgentStatus applies a status patch, writes the row, and returns the merged status.
func (s *Store) MergeAgentStatus(ctx context.Context, agentID types.AgentId, previous *orchd.AgentStatusRow, patch orchd.StatusPatch, now float64) (*orchd.AgentStatusRow, error) {
	state := "idle"
	if previous != nil {
		state = previous.State
	}
	if patch.State != "" {
		state = string(patch.State)
	}
	var before orchd.AgentStatusRow
	if previous != nil {
		before = *previous
	}
	// Each field is left out, null or a value: left out keeps the stored one, null clears it.
	modelProvider := orchd.PatchPart(patch.Model, before.ModelProvider, func(m orchd.ModelRef) string { return m.Provider })
	modelID := orchd.PatchPart(patch.Model, before.ModelId, func(m orchd.ModelRef) string { return m.Id })
	tokensIn := orchd.PatchPart(patch.Tokens, before.TokensIn, func(t orchd.ReportedTokens) float64 { return t.Input })
	tokensOut := orchd.PatchPart(patch.Tokens, before.TokensOut, func(t orchd.ReportedTokens) float64 { return t.Output })
	cacheRead := orchd.PatchPart(patch.Tokens, before.CacheRead, func(t orchd.ReportedTokens) float64 { return t.CacheRead })
	cacheWrite := orchd.PatchPart(patch.Tokens, before.CacheWrite, func(t orchd.ReportedTokens) float64 { return t.CacheWrite })
	oldContextPercent := before.ContextPercent
	contextTokens := orchd.PatchPart(patch.Context, before.ContextTokens, func(c orchd.ContextUse) float64 { return c.Tokens })
	contextPercent := oldContextPercent
	if use, set := patch.Context.Value(); set {
		contextPercent = oldContextPercent.Patched(use.Percent)
	} else if patch.Context.IsReset() {
		contextPercent = orchd.Optional[float64]{}
	}
	filesTouched := before.FilesTouched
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
	row := AgentStatusRow{AgentID: string(agentID), State: state, LastError: before.LastError.Patched(patch.LastError), ModelProvider: modelProvider, ModelID: modelID, Thinking: before.Thinking.Patched(patch.Thinking), Task: before.Task.Patched(patch.Task), DispatchID: before.DispatchId.Patched(patch.DispatchId), LastText: before.LastText.Patched(patch.LastText), CurrentFile: before.CurrentFile.Patched(patch.CurrentFile), FilesTouched: filesTouched, TokensIn: floatInt(tokensIn), TokensOut: floatInt(tokensOut), CacheRead: floatInt(cacheRead), CacheWrite: floatInt(cacheWrite), Cost: before.Cost.Patched(patch.Cost), ContextTokens: floatInt(contextTokens), ContextPercent: contextPercent, Turns: floatInt(before.Turns.Patched(patch.Turns)), SessionPath: before.SessionPath.Patched(patch.SessionPath), SessionID: before.SessionId.Patched(patch.SessionId), Project: before.Project.Patched(patch.Project), ExtensionHash: before.ExtensionHash.Patched(patch.ExtensionHash), StartedAt: floatInt(before.StartedAt.Patched(patch.StartedAt)), FinishedAt: floatInt(before.FinishedAt.Patched(patch.FinishedAt)), UpdatedAt: int64(now), BlockedMessage: before.BlockedMessage.Patched(patch.BlockedMessage)}
	if err := s.queueWrite(ctx, func(ctx context.Context, q queryer) error {
		_, err := q.Exec(ctx, stmt("INSERT INTO agent_status ("+AgentStatusColumns+") VALUES ("+placeholders(27)+") ON CONFLICT(agent_id) DO UPDATE SET state=excluded.state, last_error=excluded.last_error, model_provider=excluded.model_provider, model_id=excluded.model_id, thinking=excluded.thinking, task=excluded.task, dispatch_id=excluded.dispatch_id, last_text=excluded.last_text, current_file=excluded.current_file, files_touched=excluded.files_touched, tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out, cache_read=excluded.cache_read, cache_write=excluded.cache_write, cost=excluded.cost, context_tokens=excluded.context_tokens, context_percent=excluded.context_percent, turns=excluded.turns, session_path=excluded.session_path, session_id=excluded.session_id, project=excluded.project, extension_hash=excluded.extension_hash, started_at=excluded.started_at, finished_at=excluded.finished_at, updated_at=excluded.updated_at, blocked_message=excluded.blocked_message", row.AgentID, row.State, nullable(row.LastError), nullable(row.ModelProvider), nullable(row.ModelID), nullable(row.Thinking), nullable(row.Task), nullable(row.DispatchID), nullable(row.LastText), nullable(row.CurrentFile), nullable(row.FilesTouched), nullable(row.TokensIn), nullable(row.TokensOut), nullable(row.CacheRead), nullable(row.CacheWrite), nullable(row.Cost), nullable(row.ContextTokens), nullable(row.ContextPercent), nullable(row.Turns), nullable(row.SessionPath), nullable(row.SessionID), nullable(row.Project), nullable(row.ExtensionHash), nullable(row.StartedAt), nullable(row.FinishedAt), row.UpdatedAt, nullable(row.BlockedMessage)))
		return err
	}); err != nil {
		return nil, err
	}
	return statusRecord(row), nil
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
