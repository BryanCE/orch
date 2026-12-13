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
	rows, err := s.db.QueryContext(ctx, "SELECT "+CommandLocksColumns+" FROM command_locks WHERE pattern IN ("+strings.TrimRight(strings.Repeat("?,", len(patterns)), ",")+")", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []CommandLockRow{}
	for rows.Next() {
		row, err := ScanCommandLocks(rows.Scan)
		if err != nil {
			return nil, err
		}
		result = append(result, CommandLockRow{Pattern: row.Pattern, HostID: row.HostID, Pid: row.Pid, StartToken: row.StartToken, AgentID: row.AgentID, Command: row.Command, AcquiredAt: row.AcquiredAt})
	}
	return result, rows.Err()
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

// ReleaseCommandLocks drops every pattern one `orch lock` process instance holds.
func (s *Store) ReleaseCommandLocks(ctx context.Context, process orchd.HostedProcess) error {
	query := "DELETE FROM command_locks WHERE host_id = ? AND pid = ? AND start_token IS NULL"
	args := []any{process.Host, process.Pid}
	if process.StartToken != nil {
		query = "DELETE FROM command_locks WHERE host_id = ? AND pid = ? AND start_token = ?"
		args = append(args, *process.StartToken)
	}
	_, err := s.db.ExecContext(ctx, query, args...)
	return err
}

// LockHolder returns the process instance holding a command-lock row.
func LockHolder(row CommandLockRow) orchd.HostedProcess {
	return orchd.HostedProcess{Host: orchd.HostId(row.HostID), Pid: row.Pid, StartToken: row.StartToken}
}
