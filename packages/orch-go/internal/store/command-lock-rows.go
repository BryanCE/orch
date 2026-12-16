package store

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// CommandLockRow is one held command pattern.
type CommandLockRow struct {
	Pattern    string                 `json:"pattern"`
	HostID     string                 `json:"hostId"`
	Pid        int64                  `json:"pid"`
	StartToken orchd.Optional[string] `json:"startToken"`
	AgentID    orchd.Optional[string] `json:"agentId"`
	Command    string                 `json:"command"`
	AcquiredAt int64                  `json:"acquiredAt"`
}

// SelectCommandLocks returns held rows for these patterns, whoever holds them.
func (s *Store) SelectCommandLocks(ctx context.Context, patterns []string) ([]CommandLockRow, error) {
	if len(patterns) == 0 {
		return []CommandLockRow{}, nil
	}
	list := inList(patterns)
	return s.selectCommandLockRows(ctx, stmt("SELECT "+CommandLocksColumns+" FROM command_locks WHERE pattern IN ").and(list.text, list.args...))
}

// SelectAllCommandLocks returns every held row, whoever holds it.
func (s *Store) SelectAllCommandLocks(ctx context.Context) ([]CommandLockRow, error) {
	return s.selectCommandLockRows(ctx, stmt("SELECT "+CommandLocksColumns+" FROM command_locks"))
}

// selectCommandLockRows runs a query over CommandLocksColumns and returns its rows as CommandLockRow.
func (s *Store) selectCommandLockRows(ctx context.Context, query statement) ([]CommandLockRow, error) {
	rows, err := queryRows(ctx, s.db, query, ScanCommandLocks)
	if err != nil {
		return nil, err
	}
	result := []CommandLockRow{}
	for _, row := range rows {
		result = append(result, CommandLockRow{Pattern: row.Pattern, HostID: row.HostID, Pid: row.Pid, StartToken: orchd.OfPointer(row.StartToken), AgentID: orchd.OfPointer(row.AgentID), Command: row.Command, AcquiredAt: row.AcquiredAt})
	}
	return result, nil
}

// TakeCommandLocks takes every pattern at once, replacing rows whose holder is gone.
func (s *Store) TakeCommandLocks(ctx context.Context, held []CommandLockRow, stale []string) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		if len(stale) > 0 {
			in := inList(stale)
			if _, err := s.db.Exec(ctx, stmt("DELETE FROM command_locks WHERE pattern IN "+in.text, in.args...)); err != nil {
				return err
			}
		}
		for _, row := range held {
			if _, err := s.db.Exec(ctx, stmt("INSERT INTO command_locks (pattern, host_id, pid, start_token, agent_id, command, acquired_at) VALUES (?, ?, ?, ?, ?, ?, ?)", row.Pattern, row.HostID, row.Pid, nullable(row.StartToken), nullable(row.AgentID), row.Command, row.AcquiredAt)); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReleaseCommandLocks drops every pattern one `orch lock` process instance holds, and returns the patterns
// dropped. It reads and deletes them in one transaction.
func (s *Store) ReleaseCommandLocks(ctx context.Context, process orchd.HostedProcess) ([]string, error) {
	holder := stmt("host_id = ? AND pid = ? AND start_token IS NULL", process.Host, process.Pid)
	if process.StartToken != nil {
		holder = stmt("host_id = ? AND pid = ? AND start_token = ?", process.Host, process.Pid, *process.StartToken)
	}
	var patterns []string
	err := s.Atomically(ctx, func(ctx context.Context) error {
		var err error
		patterns, err = queryColumn[string](ctx, s.db, stmt("SELECT pattern FROM command_locks WHERE ").and(holder.text, holder.args...))
		if err != nil {
			return err
		}
		_, err = s.db.Exec(ctx, stmt("DELETE FROM command_locks WHERE "+holder.text, holder.args...))
		return err
	})
	if err != nil {
		return nil, err
	}
	return patterns, nil
}

// LockHolder returns the process instance holding a command-lock row.
func LockHolder(row CommandLockRow) orchd.HostedProcess {
	return orchd.HostedProcess{Host: orchd.HostId(row.HostID), Pid: row.Pid, StartToken: row.StartToken.Pointer()}
}
