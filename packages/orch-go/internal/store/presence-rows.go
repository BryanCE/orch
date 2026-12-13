package store

import "context"

// DeleteAgentRow deletes one agent's hub row. Every satellite, lease and ending of the agent goes with it
// by cascade. A row another row still points at refuses the delete, and sqlite says so in its foreign key
// failure.
func (s *Store) DeleteAgentRow(ctx context.Context, agentID string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM agents WHERE id = ?", agentID)
	return err
}

// SpawnerIds returns every agent id that a remaining row names as its spawner, each once.
func (s *Store) SpawnerIds(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT DISTINCT spawned_by FROM agents WHERE spawned_by IS NOT NULL")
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
