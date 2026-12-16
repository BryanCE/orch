package store

import (
	"context"
	"database/sql"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// leaseRow is one open lease: the agent it is on and the orch that holds it.
type leaseRow struct {
	AgentID  types.AgentId
	HolderID types.AgentId
}

// environmentRow is the plexer an agent is recorded in and the handle it is recorded at.
type environmentRow struct {
	AgentID  types.AgentId
	PlexerID types.BackendId
	Handle   string
}

// orphanRow is a live agent with no lease, and the agent that spawned it.
type orphanRow struct {
	AgentID   types.AgentId
	SpawnerID orchd.Optional[string]
}

// OpenLeaseRows returns every open lease, ordered by lease id.
func (s *Store) OpenLeaseRows(ctx context.Context) ([]leaseRow, error) {
	return queryRows(ctx, s.db, stmt("SELECT agent_id, orch_id FROM "+AgentLeasesTable+" WHERE until IS NULL ORDER BY id ASC"), func(scan scanRow) (leaseRow, error) {
		var row leaseRow
		err := scan(&row.AgentID, &row.HolderID)
		return row, err
	})
}

// OpenEnvironmentRows returns the plexer and open handle of every agent with no ending, ordered by agent id.
func (s *Store) OpenEnvironmentRows(ctx context.Context) ([]environmentRow, error) {
	return queryRows(ctx, s.db, stmt("SELECT p.agent_id, p.plexer_id, h.handle FROM "+AgentPlexersTable+" p"+
		" INNER JOIN "+AgentHandlesTable+" h ON h.agent_id = p.agent_id AND h.until IS NULL"+
		" LEFT JOIN "+AgentEndingsTable+" e ON e.agent_id = p.agent_id"+
		" WHERE e.agent_id IS NULL ORDER BY p.agent_id ASC"), scanInto(func(row *environmentRow) cells {
		return cells{&row.AgentID, &row.PlexerID, &row.Handle}
	}))
}

// OpenOrphanRows returns every agent with an open process, no ending, no open lease and a spawner,
// ordered by agent id.
func (s *Store) OpenOrphanRows(ctx context.Context) ([]orphanRow, error) {
	return queryRows(ctx, s.db, stmt("SELECT a.id, a.spawned_by FROM "+AgentsTable+" a"+
		" INNER JOIN "+AgentProcessesTable+" p ON p.agent_id = a.id AND p.until IS NULL"+
		" LEFT JOIN "+AgentEndingsTable+" e ON e.agent_id = a.id"+
		" LEFT JOIN "+AgentLeasesTable+" l ON l.agent_id = a.id AND l.until IS NULL"+
		" WHERE e.agent_id IS NULL AND l.agent_id IS NULL AND a.spawned_by IS NOT NULL ORDER BY a.id ASC"), func(scan scanRow) (orphanRow, error) {
		var row orphanRow
		var spawner sql.Null[string]
		err := scan(&row.AgentID, &spawner)
		row.SpawnerID = held(spawner)
		return row, err
	})
}

// AgentIDsByName returns the ids of every agent with that name, ended ones included, ordered by id.
// Names carry no uniqueness, so more than one id is an answer.
func (s *Store) AgentIDsByName(ctx context.Context, name string) ([]string, error) {
	return queryRows(ctx, s.db, stmt("SELECT id FROM "+AgentsTable+" WHERE name = ? ORDER BY id ASC", name), scanValue[string])
}
