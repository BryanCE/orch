package store

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// operatorHarnessID is the harness a raw terminal registers under, which makes its caller the operator. It is
// OPERATOR_HARNESS_ID in src/identity/operator.ts.
const operatorHarnessID = "cli"

// joinedAgent is an agent row with the ending it may not have. The join is left, so ending is nil for a live
// agent and carries the instant for a closed one.
type joinedAgent struct {
	agent  AgentsRow
	ending *AgentEndingsRow
}

// selectAgentsQuery selects every agent with its ending. A caller adds the filter and the order after it.
const selectAgentsQuery = "SELECT " + AgentsColumns + ", " + AgentEndingsColumns + " FROM " + AgentsTable +
	" LEFT JOIN " + AgentEndingsTable + " ON " + AgentEndingsTable + ".agent_id = " + AgentsTable + ".id"

// scanJoinedAgent reads one row selected as selectAgentsQuery. The ending's columns are NULL for a live agent.
func scanJoinedAgent(scan func(dest ...any) error) (joinedAgent, error) {
	var agent AgentsRow
	var endingAgent sql.NullString
	var endedAt sql.NullInt64
	var closedBy *string
	err := scan(&agent.ID, &agent.SpawnedBy, &agent.RootAgentID, &agent.HarnessID, &agent.Name, &agent.Label, &agent.Kind,
		&agent.SessionToken, &agent.ClaimedAt, &agent.CreatedAt, &endingAgent, &endedAt, &closedBy)
	if err != nil {
		return joinedAgent{}, err
	}
	joined := joinedAgent{agent: agent}
	if endingAgent.Valid {
		joined.ending = &AgentEndingsRow{AgentID: endingAgent.String, EndedAt: endedAt.Int64, ClosedBy: closedBy}
	}
	return joined, nil
}

// agentRowOf is a joined agent as the store reads it back: its ending is set only for a closed agent.
func agentRowOf(joined joinedAgent) types.AgentRow {
	row := types.AgentRow{
		ID: joined.agent.ID, SpawnedBy: joined.agent.SpawnedBy, RootAgentID: joined.agent.RootAgentID,
		HarnessID: joined.agent.HarnessID, Name: joined.agent.Name, Label: joined.agent.Label,
		Kind: types.CallerKind(joined.agent.Kind), ClaimedAt: floatPtr(joined.agent.ClaimedAt),
		SessionToken: joined.agent.SessionToken, CreatedAt: float64(joined.agent.CreatedAt),
	}
	if joined.ending != nil {
		row.Ending = &types.AgentEnding{EndedAt: float64(joined.ending.EndedAt), ClosedBy: joined.ending.ClosedBy}
	}
	return row
}

// agentRowsOf converts joined agents in the order given. It answers an empty list, not nil, when there are none.
func agentRowsOf(joined []joinedAgent) []types.AgentRow {
	rows := make([]types.AgentRow, 0, len(joined))
	for _, agent := range joined {
		rows = append(rows, agentRowOf(agent))
	}
	return rows
}

// rowExists reports whether a row of table has id.
func rowExists(ctx context.Context, q queryer, table, id string) (bool, error) {
	_, found, err := queryRow(ctx, q, "SELECT 1 FROM "+table+" WHERE id = ?", []any{id}, scanValue[int64])
	return found, err
}

// agentByIDIn returns the agent with this id, or nil when the store holds none.
func agentByIDIn(ctx context.Context, q queryer, id string) (*types.AgentRow, error) {
	joined, found, err := queryRow(ctx, q, selectAgentsQuery+" WHERE "+AgentsTable+".id = ?", []any{id}, scanJoinedAgent)
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	row := agentRowOf(joined)
	return &row, nil
}

// AgentByIDIn returns the agent with this id inside tx, or nil when the store holds none.
func AgentByIDIn(ctx context.Context, tx *sql.Tx, id string) (*types.AgentRow, error) {
	return agentByIDIn(ctx, tx, id)
}

// liveAgentID returns the id of the one agent matching where that has not ended, or nil. Every "who is this"
// lookup joins the ending, so every one spells that join the same way.
func liveAgentID(ctx context.Context, q queryer, where string, args ...any) (*string, error) {
	query := "SELECT " + AgentsTable + ".id FROM " + AgentsTable +
		" LEFT JOIN " + AgentEndingsTable + " ON " + AgentEndingsTable + ".agent_id = " + AgentsTable + ".id" +
		" WHERE (" + where + ") AND " + AgentEndingsTable + ".agent_id IS NULL LIMIT 1"
	id, found, err := queryRow(ctx, q, query, args, scanValue[string])
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// liveProcessAgentID returns the live agent registered as this process instance, or nil. A process instance names
// an agent only on its own host, and only with a start token: the same pid on two hosts is two processes, and a
// bare pid proves nothing. extra, when set, is one more condition on the agent, with its arguments.
func liveProcessAgentID(ctx context.Context, q queryer, process orchd.HostedProcess, extra string, extraArgs ...any) (*string, error) {
	if process.StartToken == nil {
		return nil, nil
	}
	query := "SELECT " + AgentsTable + ".id FROM " + AgentsTable +
		" INNER JOIN " + AgentProcessesTable + " ON " + AgentProcessesTable + ".agent_id = " + AgentsTable + ".id AND " + AgentProcessesTable + ".until IS NULL" +
		" INNER JOIN " + AgentHostsTable + " ON " + AgentHostsTable + ".agent_id = " + AgentsTable + ".id AND " + AgentHostsTable + ".until IS NULL" +
		" LEFT JOIN " + AgentEndingsTable + " ON " + AgentEndingsTable + ".agent_id = " + AgentsTable + ".id" +
		" WHERE " + AgentHostsTable + ".host_id = ? AND " + AgentProcessesTable + ".pid = ? AND " + AgentProcessesTable + ".start_token = ?" +
		" AND " + AgentEndingsTable + ".agent_id IS NULL"
	args := []any{process.Host, process.Pid, *process.StartToken}
	if extra != "" {
		query += " AND " + extra
		args = append(args, extraArgs...)
	}
	id, found, err := queryRow(ctx, q, query+" LIMIT 1", args, scanValue[string])
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// agentHostOf is where an agent runs: its open agent_hosts row. Every agent the store holds has one. An unknown
// id is an error, and so is an agent with no open row, which is a corrupt store and never "here".
func agentHostOf(ctx context.Context, q queryer, agentID string) (types.AgentLocation, error) {
	location, err := openLocationOf(ctx, q, agentID)
	if err != nil {
		return types.AgentLocation{}, err
	}
	if location != nil {
		return *location, nil
	}
	known, err := rowExists(ctx, q, AgentsTable, agentID)
	if err != nil {
		return types.AgentLocation{}, err
	}
	if !known {
		return types.AgentLocation{}, fmt.Errorf("unknown agent: %s", agentID)
	}
	return types.AgentLocation{}, fmt.Errorf("agent %s has no open host row: the store is corrupt. Reap the agent or rebuild the store.", agentID)
}

// sameStartToken reports whether two process start tokens are the same token, or both absent.
func sameStartToken(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// registeredKind is the kind a registering caller is filed as. A raw terminal is the operator, unless a spawner is
// named: then it is the agent it was started inside, and the store refuses to file it as the operator.
func registeredKind(harnessID string, spawnedBy *string) (types.CallerKind, error) {
	if harnessID != operatorHarnessID {
		return types.CallerKindSession, nil
	}
	if spawnedBy != nil {
		return "", fmt.Errorf("a %s process started inside agent %s is that agent; it is never filed as the operator", operatorHarnessID, *spawnedBy)
	}
	return types.CallerKindOperator, nil
}

// insertAgentRow writes one agent row, with every column the row holds.
func insertAgentRow(ctx context.Context, q queryer, row AgentsRow) error {
	_, err := q.ExecContext(ctx, "INSERT INTO "+AgentsTable+" ("+AgentsColumns+") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		row.ID, row.SpawnedBy, row.RootAgentID, row.HarnessID, row.Name, row.Label, row.Kind, row.SessionToken, row.ClaimedAt, row.CreatedAt)
	return err
}

// updateAgentRow sets the columns in set on one agent's row, then refreshes its view. An unknown id is an error.
func (s *Store) updateAgentRow(ctx context.Context, id, set string, args ...any) error {
	args = append(args, id)
	result, err := s.db.ExecContext(ctx, "UPDATE "+AgentsTable+" SET "+set+" WHERE id = ?", args...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return fmt.Errorf("unknown agent: %s", id)
	}
	return s.RefreshAgent(ctx, id)
}

// agentRowsWhere reads the agents selectAgentsQuery joins, under the clause given.
func (s *Store) agentRowsWhere(ctx context.Context, clause string, args ...any) ([]types.AgentRow, error) {
	joined, err := queryRows(ctx, s.db, selectAgentsQuery+clause, args, scanJoinedAgent)
	if err != nil {
		return nil, err
	}
	return agentRowsOf(joined), nil
}

// InsertAgent writes one agent row, its first host row, and refreshes its view, in one transaction.
func (s *Store) InsertAgent(ctx context.Context, input types.AgentInput) (types.AgentRow, error) {
	var row types.AgentRow
	err := s.WithTransaction(ctx, func(tx *sql.Tx) error {
		var err error
		row, err = InsertAgentIn(ctx, tx, input)
		return err
	})
	if err != nil {
		return types.AgentRow{}, err
	}
	if err := s.RefreshAgent(ctx, input.ID); err != nil {
		return types.AgentRow{}, err
	}
	return row, nil
}

// InsertAgentIn writes one agent row and its first host row inside tx, and answers the row it wrote. A spawner must
// exist, the harness must exist, and the id must be new; the agent takes its spawner's root.
func InsertAgentIn(ctx context.Context, tx *sql.Tx, input types.AgentInput) (types.AgentRow, error) {
	root := input.ID
	if input.SpawnedBy != nil {
		parentRoot, found, err := queryRow(ctx, tx, "SELECT root_agent_id FROM "+AgentsTable+" WHERE id = ?", []any{*input.SpawnedBy}, scanValue[string])
		if err != nil {
			return types.AgentRow{}, err
		}
		if !found {
			return types.AgentRow{}, fmt.Errorf("unknown spawner: %s", *input.SpawnedBy)
		}
		if err != nil {
			return types.AgentRow{}, err
		}
		root = parentRoot
	}
	harnessKnown, err := rowExists(ctx, tx, HarnessesTable, input.HarnessID)
	if err != nil {
		return types.AgentRow{}, err
	}
	if !harnessKnown {
		return types.AgentRow{}, fmt.Errorf("unknown harness: %s", input.HarnessID)
	}
	taken, err := rowExists(ctx, tx, AgentsTable, input.ID)
	if err != nil {
		return types.AgentRow{}, err
	}
	if taken {
		return types.AgentRow{}, fmt.Errorf("agent already exists: %s", input.ID)
	}
	createdAt := int64(input.CreatedAt)
	if err := EnsureHostIn(ctx, tx, input.Host, createdAt); err != nil {
		return types.AgentRow{}, err
	}
	row := AgentsRow{
		ID: input.ID, SpawnedBy: input.SpawnedBy, RootAgentID: root, HarnessID: input.HarnessID,
		Name: input.Name, Label: input.Label, Kind: string(types.CallerKindAgent), CreatedAt: createdAt,
	}
	if err := insertAgentRow(ctx, tx, row); err != nil {
		return types.AgentRow{}, err
	}
	if err := OpenLocationIn(ctx, tx, input.ID, createdAt, input.Host.Id, input.Cwd); err != nil {
		return types.AgentRow{}, err
	}
	return agentRowOf(joinedAgent{agent: row}), nil
}

// ClaimAgent stamps the agent's claim with its session token. A claim held by another token is refused, and a
// claim already held by this token is unchanged.
func (s *Store) ClaimAgent(ctx context.Context, id, sessionToken string, now int64) (types.ClaimResult, error) {
	var result types.ClaimResult
	err := s.WithTransaction(ctx, func(tx *sql.Tx) error {
		row, found, err := queryRow(ctx, tx, "SELECT claimed_at, session_token FROM "+AgentsTable+" WHERE id = ?", []any{id}, func(scan func(dest ...any) error) (struct {
			claimedAt sql.NullInt64
			token     sql.NullString
		}, error) {
			var row struct {
				claimedAt sql.NullInt64
				token     sql.NullString
			}
			err := scan(&row.claimedAt, &row.token)
			return row, err
		})
		if err != nil {
			return err
		}
		if !found {
			result = types.ClaimResult{Kind: types.ClaimResultRefused, Reason: "unknown-agent"}
			return nil
		}
		claimedAt, token := row.claimedAt, row.token
		if err != nil {
			return err
		}
		if claimedAt.Valid {
			if token.Valid && token.String == sessionToken {
				result = types.ClaimResult{Kind: types.ClaimResultUnchanged}
			} else {
				result = types.ClaimResult{Kind: types.ClaimResultRefused, Reason: "claimed-by-other"}
			}
			return nil
		}
		if _, err := tx.ExecContext(ctx, "UPDATE "+AgentsTable+" SET claimed_at = ?, session_token = ? WHERE id = ? AND claimed_at IS NULL", now, sessionToken, id); err != nil {
			return err
		}
		result = types.ClaimResult{Kind: types.ClaimResultStamped}
		return nil
	})
	if err != nil {
		return types.ClaimResult{}, err
	}
	if err := s.RefreshAgent(ctx, id); err != nil {
		return types.ClaimResult{}, err
	}
	return result, nil
}

// ReclaimAgent gives up the agent's claim and its session token.
func (s *Store) ReclaimAgent(ctx context.Context, id string) error {
	return s.updateAgentRow(ctx, id, "claimed_at = NULL, session_token = NULL")
}

// SetHarness moves an agent onto another harness. The id, name, and pane stay.
func (s *Store) SetHarness(ctx context.Context, id, harnessID string, now int64) error {
	if err := s.EnsureHarness(ctx, harnessID, harnessID, &now); err != nil {
		return err
	}
	return s.updateAgentRow(ctx, id, "harness_id = ?", harnessID)
}

// EnsureHarness records a harness, if the store does not hold it yet.
func (s *Store) EnsureHarness(ctx context.Context, id, name string, enabledAt *int64) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return EnsureHarnessIn(ctx, tx, id, name, enabledAt) })
}

// EnsureHarnessIn records a harness inside tx, if the store does not hold it yet.
func EnsureHarnessIn(ctx context.Context, tx *sql.Tx, id, name string, enabledAt *int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO "+HarnessesTable+" ("+HarnessesColumns+") VALUES (?, ?, ?) ON CONFLICT DO NOTHING", id, name, enabledAt)
	return err
}

// EnsurePlexer records a plexer, if the store does not hold it yet.
func (s *Store) EnsurePlexer(ctx context.Context, id, name string, enabledAt *int64) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return EnsurePlexerIn(ctx, tx, id, name, enabledAt) })
}

// EnsurePlexerIn records a plexer inside tx, if the store does not hold it yet.
func EnsurePlexerIn(ctx context.Context, tx *sql.Tx, id, name string, enabledAt *int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO "+PlexersTable+" ("+PlexersColumns+") VALUES (?, ?, ?) ON CONFLICT DO NOTHING", id, name, enabledAt)
	return err
}

// EndAgent records an agent's ending and closes the writes still queued for it. An ended agent reads nothing, so a
// write left open only costs every other agent a turn in the retry loop.
func (s *Store) EndAgent(ctx context.Context, agentID string, endedAt int64, closedBy *string) error {
	if _, err := s.db.ExecContext(ctx, "INSERT INTO "+AgentEndingsTable+" ("+AgentEndingsColumns+") VALUES (?, ?, ?)", agentID, endedAt, closedBy); err != nil {
		return err
	}
	if _, err := s.CloseOutboxForTarget(ctx, agentID); err != nil {
		return err
	}
	return s.RefreshAgent(ctx, agentID)
}

// SetWorktree records that an agent runs from a git worktree. A worktree is a directory on this machine, so only
// an agent here has one.
func (s *Store) SetWorktree(ctx context.Context, agent types.HereAgent, worktree types.AgentWorktree) error {
	return s.writeAgent(ctx, string(agent.ID), func(tx *sql.Tx) error {
		return SetWorktreeIn(ctx, tx, string(agent.ID), worktree)
	})
}

// SetWorktreeIn records inside tx that an agent runs from a git worktree.
func SetWorktreeIn(ctx context.Context, tx *sql.Tx, agentID string, worktree types.AgentWorktree) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO "+AgentWorktreesTable+" ("+AgentWorktreesColumns+") VALUES (?, ?, ?, ?, ?)"+
		" ON CONFLICT (agent_id) DO UPDATE SET path = excluded.path, branch = excluded.branch, base = excluded.base, provider = excluded.provider",
		agentID, worktree.Path, worktree.Branch, worktree.Base, worktree.Provider)
	return err
}

// AgentHost returns where an agent runs: its open agent_hosts row. An unknown id, or an agent with no open row,
// is an error.
func (s *Store) AgentHost(ctx context.Context, agentID string) (types.AgentLocation, error) {
	return agentHostOf(ctx, s.db, agentID)
}

// AgentHostIn is AgentHost inside tx.
func AgentHostIn(ctx context.Context, tx *sql.Tx, agentID string) (types.AgentLocation, error) {
	return agentHostOf(ctx, tx, agentID)
}

// HostsRunningLiveAgents returns every host other than except that runs an agent this orchd has not seen end, in
// sorted order.
func (s *Store) HostsRunningLiveAgents(ctx context.Context, except orchd.HostId) ([]orchd.HostId, error) {
	hostIDs, err := queryRows(ctx, s.db,
		"SELECT DISTINCT "+AgentHostsTable+".host_id FROM "+AgentHostsTable+
			" LEFT JOIN "+AgentEndingsTable+" ON "+AgentEndingsTable+".agent_id = "+AgentHostsTable+".agent_id"+
			" WHERE "+AgentHostsTable+".until IS NULL AND "+AgentEndingsTable+".agent_id IS NULL",
		nil, func(scan func(dest ...any) error) (orchd.HostId, error) {
			var id orchd.HostId
			err := scan(&id)
			return id, err
		})
	if err != nil {
		return nil, err
	}
	result := make([]orchd.HostId, 0, len(hostIDs))
	for _, id := range hostIDs {
		if id != except {
			result = append(result, id)
		}
	}
	slices.Sort(result)
	return result, nil
}

// SetOrigin stamps the host and agent that asked for this one. Written once, with the agent row.
func (s *Store) SetOrigin(ctx context.Context, agentID string, origin types.AgentOrigin) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return SetOriginIn(ctx, tx, agentID, origin) })
}

// SetOriginIn stamps, inside tx, the host and agent that asked for this one.
func SetOriginIn(ctx context.Context, tx *sql.Tx, agentID string, origin types.AgentOrigin) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO "+AgentOriginsTable+" ("+AgentOriginsColumns+") VALUES (?, ?, ?)", agentID, origin.AskedBy, origin.Spawner)
	return err
}

// OriginOf returns the host and agent that asked for this one; nil when it was asked for on this host.
func (s *Store) OriginOf(ctx context.Context, agentID string) (*types.AgentOrigin, error) {
	return originOf(ctx, s.db, agentID)
}

// OriginOfIn is OriginOf inside tx.
func OriginOfIn(ctx context.Context, tx *sql.Tx, agentID string) (*types.AgentOrigin, error) {
	return originOf(ctx, tx, agentID)
}

// originOf reads the origin row of agentID, or nil when it has none.
func originOf(ctx context.Context, q queryer, agentID string) (*types.AgentOrigin, error) {
	row, found, err := queryRow(ctx, q, "SELECT "+AgentOriginsColumns+" FROM "+AgentOriginsTable+" WHERE agent_id = ?", []any{agentID}, ScanAgentOrigins)
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &types.AgentOrigin{AskedBy: types.HostId(row.AskedByHostID), Spawner: row.SpawnerID}, nil
}

// askingHostRow is one agent another host asked this one to run, with that host's name when this store knows it.
type askingHostRow struct {
	agentID string
	hostID  string
	name    sql.NullString
}

// AskingHostNames returns, for every agent another host's orchd asked this one to run, that host's name, else its
// id when this store never learned the name. One read for a whole fleet.
func (s *Store) AskingHostNames(ctx context.Context) (map[string]string, error) {
	rows, err := queryRows(ctx, s.db,
		"SELECT "+AgentOriginsTable+".agent_id, "+AgentOriginsTable+".asked_by_host_id, "+HostsTable+".name FROM "+AgentOriginsTable+
			" LEFT JOIN "+HostsTable+" ON "+HostsTable+".id = "+AgentOriginsTable+".asked_by_host_id",
		nil, func(scan func(dest ...any) error) (askingHostRow, error) {
			var row askingHostRow
			err := scan(&row.agentID, &row.hostID, &row.name)
			return row, err
		})
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(rows))
	for _, row := range rows {
		if row.name.Valid {
			names[row.agentID] = row.name.String
		} else {
			names[row.agentID] = row.hostID
		}
	}
	return names, nil
}

// WorktreeOf returns the git worktree an agent this orchd runs works in; nil when it runs from the repo itself.
func (s *Store) WorktreeOf(ctx context.Context, agent types.HereAgent) (*types.AgentWorktree, error) {
	row, found, err := queryRow(ctx, s.db, "SELECT "+AgentWorktreesColumns+" FROM "+AgentWorktreesTable+" WHERE agent_id = ?", []any{string(agent.ID)}, ScanAgentWorktrees)
	if err != nil || !found {
		return nil, err
	}
	return &types.AgentWorktree{Path: row.Path, Branch: row.Branch, Base: row.Base, Provider: types.WorktreeProviderId(row.Provider)}, nil
}

// SetProject records the project directory agentID was launched for.
func (s *Store) SetProject(ctx context.Context, agentID, path string) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return SetProjectIn(ctx, tx, agentID, path) })
}

// SetProjectIn records, inside tx, the project directory agentID was launched for.
func SetProjectIn(ctx context.Context, tx *sql.Tx, agentID, path string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO "+AgentProjectsTable+" ("+AgentProjectsColumns+") VALUES (?, ?)"+
		" ON CONFLICT (agent_id) DO UPDATE SET path = excluded.path", agentID, path)
	return err
}

// ProjectOf returns the project directory agentID was launched for. Nil for an agent orch did not launch.
func (s *Store) ProjectOf(ctx context.Context, agentID string) (*string, error) {
	row, found, err := queryRow(ctx, s.db, "SELECT "+AgentProjectsColumns+" FROM "+AgentProjectsTable+" WHERE agent_id = ?", []any{agentID}, ScanAgentProjects)
	if err != nil || !found {
		return nil, err
	}
	return &row.Path, nil
}

// RenameAgent relabels an agent by its immutable id; names are intentionally non-unique. It answers whether the
// agent was there to rename.
func (s *Store) RenameAgent(ctx context.Context, agentID, name string) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE "+AgentsTable+" SET name = ? WHERE id = ?", name, agentID)
	if err != nil {
		return false, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if err := s.RefreshAgent(ctx, agentID); err != nil {
		return false, err
	}
	return changed == 1, nil
}

// AgentByID returns the agent with this id, or nil when the store holds none.
func (s *Store) AgentByID(ctx context.Context, id string) (*types.AgentRow, error) {
	return agentByIDIn(ctx, s.db, id)
}

// LiveAgents returns every agent that has not ended, ordered by id.
func (s *Store) LiveAgents(ctx context.Context) ([]types.AgentRow, error) {
	return s.agentRowsWhere(ctx, " WHERE "+AgentEndingsTable+".agent_id IS NULL ORDER BY "+AgentsTable+".id")
}

// PackMembers returns every agent under one root, ended or not, ordered by id.
func (s *Store) PackMembers(ctx context.Context, rootAgentID string) ([]types.AgentRow, error) {
	return s.agentRowsWhere(ctx, " WHERE "+AgentsTable+".root_agent_id = ? ORDER BY "+AgentsTable+".id", rootAgentID)
}

// ChildrenOf returns every agent spawned by one agent, ended or not, ordered by id.
func (s *Store) ChildrenOf(ctx context.Context, spawnedBy string) ([]types.AgentRow, error) {
	return s.agentRowsWhere(ctx, " WHERE "+AgentsTable+".spawned_by = ? ORDER BY "+AgentsTable+".id", spawnedBy)
}

// IsLiveAgentIdentity reports whether value has the shape of a session identity and names an agent that has not
// ended. value is what came off the wire, so every field is checked here.
func (s *Store) IsLiveAgentIdentity(ctx context.Context, value any) (bool, error) {
	record, ok := value.(map[string]any)
	if !ok {
		return false, nil
	}
	id, idOK := record["id"].(string)
	_, labelOK := record["label"].(string)
	kind, kindOK := record["kind"].(string)
	if !idOK || id == "" || !labelOK || !kindOK || kind != "session" {
		return false, nil
	}
	live, err := liveAgentID(ctx, s.db, AgentsTable+".id = ?", id)
	if err != nil {
		return false, err
	}
	return live != nil, nil
}

// AgentIDByProcess returns the live agent registered as this process instance, or nil.
func (s *Store) AgentIDByProcess(ctx context.Context, process orchd.HostedProcess) (*string, error) {
	return liveProcessAgentID(ctx, s.db, process, "")
}

// LiveProcessPids returns every pid an un-ended agent row runs as now on one host, sorted.
func (s *Store) LiveProcessPids(ctx context.Context, hostID orchd.HostId) ([]int64, error) {
	pids, err := queryRows(ctx, s.db,
		"SELECT DISTINCT "+AgentProcessesTable+".pid FROM "+AgentProcessesTable+
			" INNER JOIN "+AgentHostsTable+" ON "+AgentHostsTable+".agent_id = "+AgentProcessesTable+".agent_id AND "+AgentHostsTable+".until IS NULL"+
			" LEFT JOIN "+AgentEndingsTable+" ON "+AgentEndingsTable+".agent_id = "+AgentProcessesTable+".agent_id"+
			" WHERE "+AgentHostsTable+".host_id = ? AND "+AgentProcessesTable+".until IS NULL AND "+AgentEndingsTable+".agent_id IS NULL",
		[]any{hostID}, func(scan func(dest ...any) error) (int64, error) {
			var pid int64
			err := scan(&pid)
			return pid, err
		})
	if err != nil {
		return nil, err
	}
	result := make([]int64, 0, len(pids))
	result = append(result, pids...)
	slices.Sort(result)
	return result, nil
}

// AgentIDBySessionToken returns the id of the agent registered for one harness session by that harness's own
// session token, or nil. A session's driving agent acts as this id: its lease is held by it.
//
// It is a lookup, and a lookup never creates a store. The caller answers "no store" itself, before it opens one.
func (s *Store) AgentIDBySessionToken(ctx context.Context, sessionToken string) (*string, error) {
	return liveAgentID(ctx, s.db, AgentsTable+".session_token = ?", sessionToken)
}

// SessionRegistration is the identity a registering session gets. Repointed is true when the session's process
// named an agent that its token did not, so the token moved onto that agent. Agent is the same identity as the
// embedded one, under the name the wire carries.
type SessionRegistration struct {
	types.SessionAgentIdentity
	Repointed bool                       `json:"repointed"`
	Agent     types.SessionAgentIdentity `json:"agent"`
}

// recordPlexer records the plexer a registering session observed, and the version of it on this host. The
// plexer and handle name a pane on one machine, so they are written only for a session placed here.
func (s *Store) recordPlexer(ctx context.Context, input types.SessionAgentInput, now int64) error {
	if input.PlexerID == nil || *input.PlexerID == "" {
		return nil
	}
	if err := s.EnsurePlexer(ctx, *input.PlexerID, *input.PlexerID, nil); err != nil {
		return err
	}
	if input.PlexerVersion == nil || *input.PlexerVersion == "" {
		return nil
	}
	return s.EnsureHostPlexer(ctx, input.Host.Id, *input.PlexerID, *input.PlexerVersion, now)
}

// GetOrCreateSessionAgent registers a caller as an agent. Continuity comes from the harness's own session token
// when it exports one: that is the only key that stays put for a session's whole life. A harness exporting no token
// falls back to its open process instance. Pids are never identities either way.
func (s *Store) GetOrCreateSessionAgent(ctx context.Context, input types.SessionAgentInput) (SessionRegistration, error) {
	now := int64(input.Now)
	if err := s.EnsureHarness(ctx, input.HarnessID, input.HarnessID, &now); err != nil {
		return SessionRegistration{}, err
	}
	if err := s.EnsureHost(ctx, input.Host, now); err != nil {
		return SessionRegistration{}, err
	}
	if err := s.recordPlexer(ctx, input, now); err != nil {
		return SessionRegistration{}, err
	}
	process := orchd.HostedProcess{Host: input.Host.Id, Pid: input.Pid, StartToken: &input.StartToken}
	var repointed bool
	var identity types.SessionAgentIdentity
	err := s.WithTransaction(ctx, func(tx *sql.Tx) error {
		var err error
		token := input.SessionToken
		var existingByToken *string
		if token != nil {
			existingByToken, err = liveAgentID(ctx, tx, AgentsTable+".session_token = ?", *token)
			if err != nil {
				return err
			}
		}
		existing := existingByToken
		if existing == nil {
			if token == nil {
				existing, err = liveProcessAgentID(ctx, tx, process, "")
			} else {
				existing, err = liveProcessAgentID(ctx, tx, process, AgentsTable+".harness_id = ? AND "+AgentsTable+".session_token IS NOT NULL", input.HarnessID)
			}
			if err != nil {
				return err
			}
		}
		if existing != nil {
			id := *existing
			if token != nil && existingByToken == nil {
				if _, err := tx.ExecContext(ctx, "UPDATE "+AgentsTable+" SET label = ?, session_token = ? WHERE id = ?", input.Label, *token, id); err != nil {
					return err
				}
				repointed = true
			} else if _, err := tx.ExecContext(ctx, "UPDATE "+AgentsTable+" SET label = ? WHERE id = ?", input.Label, id); err != nil {
				return err
			}
			// A session that registers from another host moved there: its host row closes as the next opens, and
			// what named a place on the old machine goes with it.
			location, err := agentHostOf(ctx, tx, id)
			if err != nil {
				return err
			}
			if location.Host != process.Host {
				if err := RelocateIn(ctx, tx, id, now, process.Host, input.Cwd); err != nil {
					return err
				}
			}
			// The session outlives any one process instance. A superseded instance closes as the current one
			// opens; the same instance registered again keeps its open interval.
			open, err := openProcessIn(ctx, tx, id)
			if err != nil {
				return err
			}
			if open == nil || open.Host != process.Host || open.Pid != process.Pid || !sameStartToken(open.StartToken, process.StartToken) {
				if err := RecordCallerProcessIn(ctx, tx, id, now, process); err != nil {
					return err
				}
			}
			identity = types.SessionAgentIdentity{ID: id, Label: input.Label, Kind: "session"}
			return nil
		}

		// An ended agent keeps the token it ran under; the session registering again under it is a new agent, so
		// the ended one gives the token up.
		if token != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE "+AgentsTable+" SET session_token = NULL WHERE session_token = ?", *token); err != nil {
				return err
			}
		}
		id, err := shared.MintAgentId()
		if err != nil {
			return err
		}
		var parent *types.AgentRow
		if input.SpawnedBy != nil && *input.SpawnedBy != "" {
			parent, err = agentByIDIn(ctx, tx, *input.SpawnedBy)
			if err != nil {
				return err
			}
		}
		var parentID *string
		root := id
		if parent != nil {
			parentID = &parent.ID
			root = parent.RootAgentID
		}
		kind, err := registeredKind(input.HarnessID, parentID)
		if err != nil {
			return err
		}
		row := AgentsRow{
			ID: id, SpawnedBy: parentID, RootAgentID: root, HarnessID: input.HarnessID,
			Name: input.HarnessID + "-" + id[:8], Label: &input.Label, Kind: string(kind), SessionToken: token, CreatedAt: now,
		}
		if err := insertAgentRow(ctx, tx, row); err != nil {
			return err
		}
		if err := OpenLocationIn(ctx, tx, id, now, process.Host, input.Cwd); err != nil {
			return err
		}
		if err := RecordCallerProcessIn(ctx, tx, id, now, process); err != nil {
			return err
		}
		// Whoever started it holds it, as a spawner holds its spawn.
		if parent != nil {
			if _, err := AcquireLeaseIn(ctx, tx, id, parent.ID, now); err != nil {
				return err
			}
		}
		identity = types.SessionAgentIdentity{ID: id, Label: input.Label, Kind: "session"}
		return nil
	})
	if err != nil {
		return SessionRegistration{}, err
	}
	if err := s.RefreshAgent(ctx, identity.ID); err != nil {
		return SessionRegistration{}, err
	}
	return SessionRegistration{SessionAgentIdentity: identity, Repointed: repointed, Agent: identity}, nil
}

// HostByID returns one registered host, or nil. A row whose os is not a known one is refused.
func (s *Store) HostByID(ctx context.Context, id orchd.HostId) (*orchd.HostIdentity, error) {
	return hostByID(ctx, s.db, id)
}

// HostByIDIn is HostByID inside tx.
func HostByIDIn(ctx context.Context, tx *sql.Tx, id orchd.HostId) (*orchd.HostIdentity, error) {
	return hostByID(ctx, tx, id)
}

// hostByID reads one registered host, or nil when it has none.
func hostByID(ctx context.Context, q queryer, id orchd.HostId) (*orchd.HostIdentity, error) {
	row, found, err := queryRow(ctx, q, "SELECT "+HostsColumns+" FROM "+HostsTable+" WHERE id = ?", []any{id}, ScanHosts)
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	if !host.IsHostOs(row.Os) {
		return nil, fmt.Errorf("host %s has an unknown os %s", id, row.Os)
	}
	return &orchd.HostIdentity{Id: row.ID, Name: row.Name, Os: orchd.HostOs(row.Os)}, nil
}
