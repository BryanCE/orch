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
	return queryRows(ctx, s.db, stmt("SELECT DISTINCT spawned_by FROM agents WHERE spawned_by IS NOT NULL"), scanValue[string])
}
