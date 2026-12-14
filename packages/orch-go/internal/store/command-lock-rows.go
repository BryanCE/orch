package store

import (
	"context"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// CommandLockRow is one held command pattern.
type CommandLockRow struct {
	Pattern    string  `json:"pattern"`
	HostID     string  `json:"hostId"`
	Pid        int64   `json:"pid"`
	StartToken *string `json:"startToken"`
	AgentID    *string `json:"agentId"`
	Command    string  `json:"command"`
	AcquiredAt int64   `json:"acquiredAt"`
}

// SelectCommandLocks returns held rows for these patterns, whoever holds them.
func (s *Store) SelectCommandLocks(ctx context.Context, patterns []string) ([]CommandLockRow, error) {
	if len(patterns) == 0 {
		return []CommandLockRow{}, nil
	}
	args := make([]any, len(patterns))
	for i, pattern := range patterns {
		args[i] = pattern
	}
	return s.selectCommandLockRows(ctx, "SELECT "+CommandLocksColumns+" FROM command_locks WHERE pattern IN ("+strings.TrimRight(strings.Repeat("?,", len(patterns)), ",")+")", args)
}

// SelectAllCommandLocks returns every held row, whoever holds it.
func (s *Store) SelectAllCommandLocks(ctx context.Context) ([]CommandLockRow, error) {
	return s.selectCommandLockRows(ctx, "SELECT "+CommandLocksColumns+" FROM command_locks", nil)
}

// selectCommandLockRows runs a query over CommandLocksColumns and returns its rows as CommandLockRow.
func (s *Store) selectCommandLockRows(ctx context.Context, query string, args []any) ([]CommandLockRow, error) {
	rows, err := queryRows(ctx, s.db, query, args, ScanCommandLocks)
	if err != nil {
		return nil, err
	}
	result := []CommandLockRow{}
	for _, row := range rows {
		result = append(result, CommandLockRow{Pattern: row.Pattern, HostID: row.HostID, Pid: row.Pid, StartToken: row.StartToken, AgentID: row.AgentID, Command: row.Command, AcquiredAt: row.AcquiredAt})
	}
	return result, nil
}

// TakeCommandLocks takes every pattern at once, replacing rows whose holder is gone.
func (s *Store) TakeCommandLocks(ctx context.Context, held []CommandLockRow, stale []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	if len(stale) > 0 {
		args := make([]any, len(stale))
		for i, pattern := range stale {
			args[i] = pattern
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM command_locks WHERE pattern IN ("+strings.TrimRight(strings.Repeat("?,", len(stale)), ",")+")", args...); err != nil {
			return err
		}
	}
	for _, row := range held {
		if _, err := tx.ExecContext(ctx, "INSERT INTO command_locks (pattern, host_id, pid, start_token, agent_id, command, acquired_at) VALUES (?, ?, ?, ?, ?, ?, ?)", row.Pattern, row.HostID, row.Pid, row.StartToken, row.AgentID, row.Command, row.AcquiredAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ReleaseCommandLocks drops every pattern one `orch lock` process instance holds, and returns the patterns
// dropped. It reads and deletes them in one transaction.
func (s *Store) ReleaseCommandLocks(ctx context.Context, process orchd.HostedProcess) ([]string, error) {
	where := "host_id = ? AND pid = ? AND start_token IS NULL"
	args := []any{process.Host, process.Pid}
	if process.StartToken != nil {
		where = "host_id = ? AND pid = ? AND start_token = ?"
		args = append(args, *process.StartToken)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer rollback(tx)
	patterns, err := queryColumn[string](ctx, tx, "SELECT pattern FROM command_locks WHERE "+where, args)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM command_locks WHERE "+where, args...); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return patterns, nil
}

// LockHolder returns the process instance holding a command-lock row.
func LockHolder(row CommandLockRow) orchd.HostedProcess {
	return orchd.HostedProcess{Host: orchd.HostId(row.HostID), Pid: row.Pid, StartToken: row.StartToken}
}
