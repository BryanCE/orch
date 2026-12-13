package store

import "context"

// LeaseRow is one open lease: the agent it is on and the orch that holds it.
type LeaseRow struct {
	AgentID  string
	HolderID string
}

// EnvironmentRow is the plexer an agent is recorded in and the handle it is recorded at.
type EnvironmentRow struct {
	AgentID  string
	PlexerID string
	Handle   string
}

// OrphanRow is a live agent with no lease, and the agent that spawned it.
type OrphanRow struct {
	AgentID   string
	SpawnerID *string
}

// OpenLeaseRows returns every open lease, ordered by lease id.
func (s *Store) OpenLeaseRows(ctx context.Context) ([]LeaseRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT agent_id, orch_id FROM "+AgentLeasesTable+" WHERE until IS NULL ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []LeaseRow{}
	for rows.Next() {
		var row LeaseRow
		if err := rows.Scan(&row.AgentID, &row.HolderID); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// OpenEnvironmentRows returns the plexer and open handle of every agent with no ending, ordered by agent id.
func (s *Store) OpenEnvironmentRows(ctx context.Context) ([]EnvironmentRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT p.agent_id, p.plexer_id, h.handle FROM "+AgentPlexersTable+" p"+
		" INNER JOIN "+AgentHandlesTable+" h ON h.agent_id = p.agent_id AND h.until IS NULL"+
		" LEFT JOIN "+AgentEndingsTable+" e ON e.agent_id = p.agent_id"+
		" WHERE e.agent_id IS NULL ORDER BY p.agent_id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []EnvironmentRow{}
	for rows.Next() {
		var row EnvironmentRow
		if err := rows.Scan(&row.AgentID, &row.PlexerID, &row.Handle); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// OpenOrphanRows returns every agent with an open process, no ending, no open lease and a spawner,
// ordered by agent id.
func (s *Store) OpenOrphanRows(ctx context.Context) ([]OrphanRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT a.id, a.spawned_by FROM "+AgentsTable+" a"+
		" INNER JOIN "+AgentProcessesTable+" p ON p.agent_id = a.id AND p.until IS NULL"+
		" LEFT JOIN "+AgentEndingsTable+" e ON e.agent_id = a.id"+
		" LEFT JOIN "+AgentLeasesTable+" l ON l.agent_id = a.id AND l.until IS NULL"+
		" WHERE e.agent_id IS NULL AND l.agent_id IS NULL AND a.spawned_by IS NOT NULL ORDER BY a.id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []OrphanRow{}
	for rows.Next() {
		var row OrphanRow
		if err := rows.Scan(&row.AgentID, &row.SpawnerID); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// AgentIDsByName returns the ids of every agent with that name, ended ones included, ordered by id.
// Names carry no uniqueness, so more than one id is an answer.
func (s *Store) AgentIDsByName(ctx context.Context, name string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM "+AgentsTable+" WHERE name = ? ORDER BY id ASC", name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
