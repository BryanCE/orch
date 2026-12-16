package store

import (
	"context"
	"database/sql"
	"encoding/json"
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
func scanJoinedAgent(scan scanRow) (joinedAgent, error) {
	var agent AgentsRow
	var endingAgent sql.NullString
	var endedAt sql.NullInt64
	var closedBy orchd.Optional[string]
	err := scan(&agent.ID, column(&agent.SpawnedBy), &agent.RootAgentID, &agent.HarnessID, &agent.Name, column(&agent.Label), &agent.Kind,
		column(&agent.SessionToken), column(&agent.ClaimedAt), &agent.CreatedAt, &endingAgent, &endedAt, column(&closedBy))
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
		ID: types.AgentId(joined.agent.ID), SpawnedBy: joined.agent.SpawnedBy, RootAgentID: types.AgentId(joined.agent.RootAgentID),
		HarnessID: types.AdapterId(joined.agent.HarnessID), Name: joined.agent.Name, Label: joined.agent.Label,
		Kind: orchd.CallerKind(joined.agent.Kind), ClaimedAt: floatColumn(joined.agent.ClaimedAt),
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
	_, found, err := queryRow(ctx, q, stmt("SELECT 1 FROM "+table+" WHERE id = ?", id), scanValue[int64])
	return found, err
}

// agentByIDIn returns the agent with this id, or nil when the store holds none.
func agentByIDIn(ctx context.Context, q queryer, id string) (*types.AgentRow, error) {
	return queryRecord(ctx, q, stmt(selectAgentsQuery+" WHERE "+AgentsTable+".id = ?", id), scanJoinedAgent, func(joined joinedAgent) (types.AgentRow, error) {
		return agentRowOf(joined), nil
	})
}

// liveAgentID returns the id of the one agent matching where that has not ended, or nil. Every "who is this"
// lookup joins the ending, so every one spells that join the same way.
func liveAgentID(ctx context.Context, q queryer, where statement) (*string, error) {
	query := stmt("SELECT "+AgentsTable+".id FROM "+AgentsTable+
		" LEFT JOIN "+AgentEndingsTable+" ON "+AgentEndingsTable+".agent_id = "+AgentsTable+".id"+
		" WHERE (").and(where.text, where.args...).and(") AND " + AgentEndingsTable + ".agent_id IS NULL LIMIT 1")
	id, found, err := queryRow(ctx, q, query, scanValue[string])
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
func liveProcessAgentID(ctx context.Context, q queryer, process orchd.HostedProcess, extra statement) (*string, error) {
	if !process.StartToken.Set {
		return nil, nil
	}
	query := stmt("SELECT "+AgentsTable+".id FROM "+AgentsTable+
		" INNER JOIN "+AgentProcessesTable+" ON "+AgentProcessesTable+".agent_id = "+AgentsTable+".id AND "+AgentProcessesTable+".until IS NULL"+
		" INNER JOIN "+AgentHostsTable+" ON "+AgentHostsTable+".agent_id = "+AgentsTable+".id AND "+AgentHostsTable+".until IS NULL"+
		" LEFT JOIN "+AgentEndingsTable+" ON "+AgentEndingsTable+".agent_id = "+AgentsTable+".id"+
		" WHERE "+AgentHostsTable+".host_id = ? AND "+AgentProcessesTable+".pid = ? AND "+AgentProcessesTable+".start_token = ?"+
		" AND "+AgentEndingsTable+".agent_id IS NULL", process.Host, process.Pid, process.StartToken.Value)
	if extra.text != "" {
		query = query.and(" AND "+extra.text, extra.args...)
	}
	id, found, err := queryRow(ctx, q, query.and(" LIMIT 1"), scanValue[string])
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
func agentHostOf(ctx context.Context, q queryer, agentID types.AgentId) (types.AgentLocation, error) {
	location, err := openLocationOf(ctx, q, agentID)
	if err != nil {
		return types.AgentLocation{}, err
	}
	if location != nil {
		return *location, nil
	}
	known, err := rowExists(ctx, q, AgentsTable, string(agentID))
	if err != nil {
		return types.AgentLocation{}, err
	}
	if !known {
		return types.AgentLocation{}, fmt.Errorf("unknown agent: %s", agentID)
	}
	return types.AgentLocation{}, fmt.Errorf("agent %s has no open host row: the store is corrupt. Reap the agent or rebuild the store.", agentID)
}

// registeredKind is the kind a registering caller is filed as. A raw terminal is the operator, unless a spawner is
// named: then it is the agent it was started inside, and the store refuses to file it as the operator.
func registeredKind(harnessID types.AdapterId, spawnedBy orchd.Optional[string]) (types.CallerKind, error) {
	if harnessID != operatorHarnessID {
		return orchd.CallerKindSession, nil
	}
	if spawnedBy.Set {
		return "", fmt.Errorf("a %s process started inside agent %s is that agent; it is never filed as the operator", operatorHarnessID, spawnedBy.Value)
	}
	return orchd.CallerKindOperator, nil
}

// insertAgentRow writes one agent row, with every column the row holds.
func insertAgentRow(ctx context.Context, q queryer, row AgentsRow) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO "+AgentsTable+" ("+AgentsColumns+") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", row.ID, nullable(row.SpawnedBy), row.RootAgentID, row.HarnessID, row.Name, nullable(row.Label), row.Kind, nullable(row.SessionToken), nullable(row.ClaimedAt), row.CreatedAt))
	return err
}

// updateAgentRow sets the columns in set on one agent's row, then refreshes its view. An unknown id is an error.
func (s *Store) updateAgentRow(ctx context.Context, id types.AgentId, set statement) error {
	update := stmt("UPDATE "+AgentsTable+" SET ").and(set.text, set.args...).and(" WHERE id = ?", id)
	if err := execOne(ctx, s.db, update, fmt.Errorf("unknown agent: %s", id)); err != nil {
		return err
	}
	return s.RefreshAgent(ctx, id)
}

// agentRowsWhere reads the agents selectAgentsQuery joins, under the clause given.
func (s *Store) agentRowsWhere(ctx context.Context, clause statement) ([]types.AgentRow, error) {
	joined, err := queryRows(ctx, s.db, stmt(selectAgentsQuery).and(clause.text, clause.args...), scanJoinedAgent)
	if err != nil {
		return nil, err
	}
	return agentRowsOf(joined), nil
}

// InsertAgent writes one agent row, its first host row, and refreshes its view, in one transaction.
func (s *Store) InsertAgent(ctx context.Context, input types.AgentInput) (types.AgentRow, error) {
	var row types.AgentRow
	err := s.Atomically(ctx, func(ctx context.Context) error {
		var err error
		row, err = insertAgent(ctx, s.db, input)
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

// insertAgent writes one agent row and its first host row, and answers the row it wrote. A spawner must
// exist, the harness must exist, and the id must be new; the agent takes its spawner's root.
func insertAgent(ctx context.Context, q queryer, input types.AgentInput) (types.AgentRow, error) {
	root := input.ID
	if input.SpawnedBy.Set {
		parentRoot, found, err := queryRow(ctx, q, stmt("SELECT root_agent_id FROM "+AgentsTable+" WHERE id = ?", input.SpawnedBy.Value), scanValue[string])
		if err != nil {
			return types.AgentRow{}, err
		}
		if !found {
			return types.AgentRow{}, fmt.Errorf("unknown spawner: %s", input.SpawnedBy.Value)
		}
		if err != nil {
			return types.AgentRow{}, err
		}
		root = types.AgentId(parentRoot)
	}
	harnessKnown, err := rowExists(ctx, q, HarnessesTable, string(input.HarnessID))
	if err != nil {
		return types.AgentRow{}, err
	}
	if !harnessKnown {
		return types.AgentRow{}, fmt.Errorf("unknown harness: %s", input.HarnessID)
	}
	taken, err := rowExists(ctx, q, AgentsTable, string(input.ID))
	if err != nil {
		return types.AgentRow{}, err
	}
	if taken {
		return types.AgentRow{}, fmt.Errorf("agent already exists: %s", input.ID)
	}
	createdAt := int64(input.CreatedAt)
	if err := ensureHost(ctx, q, input.Host, createdAt); err != nil {
		return types.AgentRow{}, err
	}
	row := AgentsRow{
		ID: string(input.ID), SpawnedBy: input.SpawnedBy, RootAgentID: string(root), HarnessID: string(input.HarnessID),
		Name: input.Name, Label: input.Label, Kind: string(orchd.CallerKindAgent), CreatedAt: createdAt,
	}
	if err := insertAgentRow(ctx, q, row); err != nil {
		return types.AgentRow{}, err
	}
	if err := openLocation(ctx, q, input.ID, createdAt, input.Host.Id, input.Cwd); err != nil {
		return types.AgentRow{}, err
	}
	return agentRowOf(joinedAgent{agent: row}), nil
}

// ClaimAgent stamps the agent's claim with its session token. A claim held by another token is refused, and a
// claim already held by this token is unchanged.
func (s *Store) ClaimAgent(ctx context.Context, id types.AgentId, sessionToken string, now int64) (types.ClaimResult, error) {
	var result types.ClaimResult
	err := s.Atomically(ctx, func(ctx context.Context) error {
		row, found, err := queryRow(ctx, s.db, stmt("SELECT claimed_at, session_token FROM "+AgentsTable+" WHERE id = ?", id), func(scan scanRow) (struct {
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
		if _, err := s.db.Exec(ctx, stmt("UPDATE "+AgentsTable+" SET claimed_at = ?, session_token = ? WHERE id = ? AND claimed_at IS NULL", now, sessionToken, id)); err != nil {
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
func (s *Store) ReclaimAgent(ctx context.Context, id types.AgentId) error {
	return s.updateAgentRow(ctx, id, stmt("claimed_at = NULL, session_token = NULL"))
}

// SetHarness moves an agent onto another harness. The id, name, and pane stay.
func (s *Store) SetHarness(ctx context.Context, id types.AgentId, harnessID types.AdapterId, now int64) error {
	if err := s.EnsureHarness(ctx, string(harnessID), string(harnessID), &now); err != nil {
		return err
	}
	return s.updateAgentRow(ctx, id, stmt("harness_id = ?", harnessID))
}

// EnsureHarness records a harness, if the store does not hold it yet.
func (s *Store) EnsureHarness(ctx context.Context, id, name string, enabledAt *int64) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return ensureHarness(ctx, s.db, id, name, enabledAt) })
}

// ensureHarness records a harness, if the store does not hold it yet.
func ensureHarness(ctx context.Context, q queryer, id, name string, enabledAt *int64) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO "+HarnessesTable+" ("+HarnessesColumns+") VALUES (?, ?, ?) ON CONFLICT DO NOTHING", id, name, enabledAt))
	return err
}

// EnsurePlexer records a plexer, if the store does not hold it yet.
func (s *Store) EnsurePlexer(ctx context.Context, id, name string, enabledAt *int64) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return ensurePlexer(ctx, s.db, id, name, enabledAt) })
}

// ensurePlexer records a plexer, if the store does not hold it yet.
func ensurePlexer(ctx context.Context, q queryer, id, name string, enabledAt *int64) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO "+PlexersTable+" ("+PlexersColumns+") VALUES (?, ?, ?) ON CONFLICT DO NOTHING", id, name, enabledAt))
	return err
}

// EndAgent records an agent's ending and closes the writes still queued for it. An ended agent reads nothing, so a
// write left open only costs every other agent a turn in the retry loop. closedBy is "" when no agent closed it.
func (s *Store) EndAgent(ctx context.Context, agentID types.AgentId, endedAt int64, closedBy string) error {
	if _, err := s.db.Exec(ctx, stmt("INSERT INTO "+AgentEndingsTable+" ("+AgentEndingsColumns+") VALUES (?, ?, ?)", agentID, endedAt, textColumn(closedBy))); err != nil {
		return err
	}
	if _, err := s.CloseOutboxForTarget(ctx, string(agentID)); err != nil {
		return err
	}
	if err := closeQuestions(ctx, s.db, stmt("agent_id = ?", agentID), endedAt); err != nil {
		return err
	}
	return s.RefreshAgent(ctx, agentID)
}

// SetWorktree records that an agent runs from a git worktree. A worktree is a directory on this machine, so only
// an agent here has one.
func (s *Store) SetWorktree(ctx context.Context, agent types.HereAgent, worktree types.AgentWorktree) error {
	return s.writeAgent(ctx, agent.ID, func(ctx context.Context) error {
		return setWorktree(ctx, s.db, agent.ID, worktree)
	})
}

// setWorktree records that an agent runs from a git worktree.
func setWorktree(ctx context.Context, q queryer, agentID types.AgentId, worktree types.AgentWorktree) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO "+AgentWorktreesTable+" ("+AgentWorktreesColumns+") VALUES (?, ?, ?, ?, ?)"+
		" ON CONFLICT (agent_id) DO UPDATE SET path = excluded.path, branch = excluded.branch, base = excluded.base, provider = excluded.provider", agentID, worktree.Path, worktree.Branch, worktree.Base, worktree.Provider))
	return err
}

// AgentHost returns where an agent runs: its open agent_hosts row. An unknown id, or an agent with no open row,
// is an error.
func (s *Store) AgentHost(ctx context.Context, agentID types.AgentId) (types.AgentLocation, error) {
	return agentHostOf(ctx, s.db, agentID)
}

// HostsRunningLiveAgents returns every host other than except that runs an agent this orchd has not seen end, in
// sorted order.
func (s *Store) HostsRunningLiveAgents(ctx context.Context, except orchd.HostId) ([]orchd.HostId, error) {
	hostIDs, err := queryRows(ctx, s.db, stmt("SELECT DISTINCT "+AgentHostsTable+".host_id FROM "+AgentHostsTable+
		" LEFT JOIN "+AgentEndingsTable+" ON "+AgentEndingsTable+".agent_id = "+AgentHostsTable+".agent_id"+
		" WHERE "+AgentHostsTable+".until IS NULL AND "+AgentEndingsTable+".agent_id IS NULL"), func(scan scanRow) (orchd.HostId, error) {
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
func (s *Store) SetOrigin(ctx context.Context, agentID types.AgentId, origin types.AgentOrigin) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return setOrigin(ctx, s.db, agentID, origin) })
}

// setOrigin stamps,, the host and agent that asked for this one.
func setOrigin(ctx context.Context, q queryer, agentID types.AgentId, origin types.AgentOrigin) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO "+AgentOriginsTable+" ("+AgentOriginsColumns+") VALUES (?, ?, ?)", agentID, origin.AskedBy, nullable(origin.Spawner)))
	return err
}

// OriginOf returns the host and agent that asked for this one; nil when it was asked for on this host.
func (s *Store) OriginOf(ctx context.Context, agentID types.AgentId) (*types.AgentOrigin, error) {
	return originOf(ctx, s.db, agentID)
}

// originOf reads the origin row of agentID, or nil when it has none.
func originOf(ctx context.Context, q queryer, agentID types.AgentId) (*types.AgentOrigin, error) {
	return queryRecord(ctx, q, stmt("SELECT "+AgentOriginsColumns+" FROM "+AgentOriginsTable+" WHERE agent_id = ?", agentID), ScanAgentOrigins, func(row AgentOriginsRow) (types.AgentOrigin, error) {
		return types.AgentOrigin{AskedBy: orchd.HostId(row.AskedByHostID), Spawner: row.SpawnerID}, nil
	})
}

// askingHostRow is one agent another host asked this one to run, with that host's name when this store knows it.
type askingHostRow struct {
	agentID types.AgentId
	hostID  orchd.HostId
	name    sql.NullString
}

// AskingHostNames returns, for every agent another host's orchd asked this one to run, that host's name, else its
// id when this store never learned the name. One read for a whole fleet.
func (s *Store) AskingHostNames(ctx context.Context) (map[string]string, error) {
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+AgentOriginsTable+".agent_id, "+AgentOriginsTable+".asked_by_host_id, "+HostsTable+".name FROM "+AgentOriginsTable+
		" LEFT JOIN "+HostsTable+" ON "+HostsTable+".id = "+AgentOriginsTable+".asked_by_host_id"), func(scan scanRow) (askingHostRow, error) {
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
			names[string(row.agentID)] = row.name.String
		} else {
			names[string(row.agentID)] = string(row.hostID)
		}
	}
	return names, nil
}

// WorktreeOf returns the git worktree an agent this orchd runs works in; nil when it runs from the repo itself.
func (s *Store) WorktreeOf(ctx context.Context, agent types.HereAgent) (*types.AgentWorktree, error) {
	row, found, err := queryRow(ctx, s.db, stmt("SELECT "+AgentWorktreesColumns+" FROM "+AgentWorktreesTable+" WHERE agent_id = ?", string(agent.ID)), ScanAgentWorktrees)
	if err != nil || !found {
		return nil, err
	}
	return &types.AgentWorktree{Path: row.Path, Branch: row.Branch, Base: row.Base, Provider: types.WorktreeProviderId(row.Provider)}, nil
}

// SetProject records the project directory agentID was launched for.
func (s *Store) SetProject(ctx context.Context, agentID types.AgentId, path string) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return setProject(ctx, s.db, agentID, path) })
}

// setProject records,, the project directory agentID was launched for.
func setProject(ctx context.Context, q queryer, agentID types.AgentId, path string) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO "+AgentProjectsTable+" ("+AgentProjectsColumns+") VALUES (?, ?)"+
		" ON CONFLICT (agent_id) DO UPDATE SET path = excluded.path", agentID, path))
	return err
}

// ProjectOf returns the project directory agentID was launched for. Absent for an agent orch did not launch.
func (s *Store) ProjectOf(ctx context.Context, agentID types.AgentId) (orchd.Optional[string], error) {
	row, found, err := queryRow(ctx, s.db, stmt("SELECT "+AgentProjectsColumns+" FROM "+AgentProjectsTable+" WHERE agent_id = ?", agentID), ScanAgentProjects)
	return orchd.Maybe(row.Path, found), err
}

// RenameAgent relabels an agent by its immutable id; names are intentionally non-unique. It answers whether the
// agent was there to rename.
func (s *Store) RenameAgent(ctx context.Context, agentID types.AgentId, name string) (bool, error) {
	result, err := s.db.Exec(ctx, stmt("UPDATE "+AgentsTable+" SET name = ? WHERE id = ?", name, agentID))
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
func (s *Store) AgentByID(ctx context.Context, id types.AgentId) (*types.AgentRow, error) {
	return agentByIDIn(ctx, s.db, string(id))
}

// LiveAgents returns every agent that has not ended, ordered by id.
func (s *Store) LiveAgents(ctx context.Context) ([]types.AgentRow, error) {
	return s.agentRowsWhere(ctx, stmt(" WHERE "+AgentEndingsTable+".agent_id IS NULL ORDER BY "+AgentsTable+".id"))
}

// packMembers returns every agent under one root, ended or not, ordered by id.
func (s *Store) packMembers(ctx context.Context, rootAgentID types.AgentId) ([]types.AgentRow, error) {
	return s.agentRowsWhere(ctx, stmt(" WHERE "+AgentsTable+".root_agent_id = ? ORDER BY "+AgentsTable+".id", rootAgentID))
}

// ChildrenOf returns every agent spawned by one agent, ended or not, ordered by id.
func (s *Store) ChildrenOf(ctx context.Context, spawnedBy string) ([]types.AgentRow, error) {
	return s.agentRowsWhere(ctx, stmt(" WHERE "+AgentsTable+".spawned_by = ? ORDER BY "+AgentsTable+".id", spawnedBy))
}

// isLiveAgentIdentity reports whether raw JSON has the shape of a session identity and names an agent that has not
// ended. The identity is decoded at this boundary.
func (s *Store) isLiveAgentIdentity(ctx context.Context, raw json.RawMessage) (bool, error) {
	var identity orchd.RegisteredSession
	var labelled struct {
		Label orchd.Optional[string] `json:"label"`
	}
	if json.Unmarshal(raw, &identity) != nil || json.Unmarshal(raw, &labelled) != nil {
		return false, nil
	}
	if identity.Id == "" || !labelled.Label.Set || identity.Kind != sessionAgentKind {
		return false, nil
	}
	live, err := liveAgentID(ctx, s.db, stmt(AgentsTable+".id = ?", identity.Id))
	if err != nil {
		return false, err
	}
	return live != nil, nil
}

// AgentIDByProcess returns the live agent registered as this process instance, or nil.
func (s *Store) AgentIDByProcess(ctx context.Context, process orchd.HostedProcess) (*string, error) {
	return liveProcessAgentID(ctx, s.db, process, statement{})
}

// LiveProcessPids returns every pid an un-ended agent row runs as now on one host, sorted.
func (s *Store) LiveProcessPids(ctx context.Context, hostID orchd.HostId) ([]int64, error) {
	pids, err := queryColumn[int64](ctx, s.db, stmt(
		"SELECT DISTINCT "+AgentProcessesTable+".pid FROM "+AgentProcessesTable+
			" INNER JOIN "+AgentHostsTable+" ON "+AgentHostsTable+".agent_id = "+AgentProcessesTable+".agent_id AND "+AgentHostsTable+".until IS NULL"+
			" LEFT JOIN "+AgentEndingsTable+" ON "+AgentEndingsTable+".agent_id = "+AgentProcessesTable+".agent_id"+
			" WHERE "+AgentHostsTable+".host_id = ? AND "+AgentProcessesTable+".until IS NULL AND "+AgentEndingsTable+".agent_id IS NULL", hostID))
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
	return liveAgentID(ctx, s.db, stmt(AgentsTable+".session_token = ?", sessionToken))
}

// sessionAgent is the agent a session registered as. Its kind is always "session", which only the
// JSON form carries.
type sessionAgent struct {
	ID    types.AgentId
	Label string
}

// sessionAgentKind is the kind every session agent has on the wire.
const sessionAgentKind = "session"

// sessionRegistration is the identity a registering session gets. Repointed is true when the session's process
// named an agent that its token did not, so the token moved onto that agent.
type sessionRegistration struct {
	sessionAgent
	Repointed bool
}

// MarshalJSON writes the registration as the wire carries it: the identity's own keys, whether it was
// repointed, and the same identity again under agent.
func (r sessionRegistration) MarshalJSON() ([]byte, error) {
	id, err := json.Marshal(r.ID)
	if err != nil {
		return nil, err
	}
	label, err := json.Marshal(r.Label)
	if err != nil {
		return nil, err
	}
	kind, err := json.Marshal(sessionAgentKind)
	if err != nil {
		return nil, err
	}
	identity := fmt.Sprintf(`"id":%s,"label":%s,"kind":%s`, id, label, kind)
	return fmt.Appendf(nil, `{%s,"repointed":%t,"agent":{%s}}`, identity, r.Repointed, identity), nil
}

// recordPlexer records the plexer a registering session observed, and the version of it on this host. The
// plexer and handle name a pane on one machine, so they are written only for a session placed here.
func (s *Store) recordPlexer(ctx context.Context, input types.SessionAgentInput, now int64) error {
	if !input.PlexerID.Set || input.PlexerID.Value == "" {
		return nil
	}
	if err := s.EnsurePlexer(ctx, input.PlexerID.Value, input.PlexerID.Value, nil); err != nil {
		return err
	}
	if !input.PlexerVersion.Set || input.PlexerVersion.Value == "" {
		return nil
	}
	return s.ensureHostPlexer(ctx, input.Host.Id, types.BackendId(input.PlexerID.Value), input.PlexerVersion.Value, now)
}

// GetOrCreateSessionAgent registers a caller as an agent. Continuity comes from the harness's own session token
// when it exports one: that is the only key that stays put for a session's whole life. A harness exporting no token
// falls back to its open process instance. Pids are never identities either way.
func (s *Store) GetOrCreateSessionAgent(ctx context.Context, input types.SessionAgentInput) (sessionRegistration, error) {
	now := int64(input.Now)
	if err := s.EnsureHarness(ctx, string(input.HarnessID), string(input.HarnessID), &now); err != nil {
		return sessionRegistration{}, err
	}
	if err := s.ensureHost(ctx, input.Host, now); err != nil {
		return sessionRegistration{}, err
	}
	if err := s.recordPlexer(ctx, input, now); err != nil {
		return sessionRegistration{}, err
	}
	process := orchd.HostedProcess{Host: input.Host.Id, Pid: input.Pid, StartToken: orchd.Some(input.StartToken)}
	var repointed bool
	var identity sessionAgent
	err := s.Atomically(ctx, func(ctx context.Context) error {
		existingByToken, existing, err := s.findLiveSessionAgent(ctx, input, process)
		if err != nil {
			return err
		}
		if existing != nil {
			repoint := input.SessionToken.Set && existingByToken == nil
			identity, repointed, err = s.attachExistingSessionAgent(ctx, input, process, now, types.AgentId(*existing), repoint)
			return err
		}
		identity, err = s.startSessionAgent(ctx, input, process, now)
		return err
	})
	if err != nil {
		return sessionRegistration{}, err
	}
	if err := s.RefreshAgent(ctx, identity.ID); err != nil {
		return sessionRegistration{}, err
	}
	return sessionRegistration{sessionAgent: identity, Repointed: repointed}, nil
}

// findLiveSessionAgent finds the live agent of a session by its token, and failing that by the live process of the
// caller. It returns the token match apart from the process match, so the caller can tell a repoint from a plain attach.
func (s *Store) findLiveSessionAgent(ctx context.Context, input types.SessionAgentInput, process orchd.HostedProcess) (*string, *string, error) {
	var existingByToken *string
	if input.SessionToken.Set {
		var err error
		existingByToken, err = liveAgentID(ctx, s.db, stmt(AgentsTable+".session_token = ?", input.SessionToken.Value))
		if err != nil {
			return nil, nil, err
		}
	}
	if existingByToken != nil {
		return existingByToken, existingByToken, nil
	}
	if !input.SessionToken.Set {
		existing, err := liveProcessAgentID(ctx, s.db, process, statement{})
		return existingByToken, existing, err
	}
	existing, err := liveProcessAgentID(ctx, s.db, process, stmt(AgentsTable+".harness_id = ? AND "+AgentsTable+".session_token IS NOT NULL", input.HarnessID))
	return existingByToken, existing, err
}

// attachExistingSessionAgent registers a caller under a live agent it already has. The agent takes the caller's label,
// and the token too when the caller repoints it.
func (s *Store) attachExistingSessionAgent(ctx context.Context, input types.SessionAgentInput, process orchd.HostedProcess, now int64, id types.AgentId, repoint bool) (sessionAgent, bool, error) {
	if repoint {
		if _, err := s.db.Exec(ctx, stmt("UPDATE "+AgentsTable+" SET label = ?, session_token = ? WHERE id = ?", input.Label, input.SessionToken.Value, id)); err != nil {
			return sessionAgent{}, false, err
		}
	} else if _, err := s.db.Exec(ctx, stmt("UPDATE "+AgentsTable+" SET label = ? WHERE id = ?", input.Label, id)); err != nil {
		return sessionAgent{}, false, err
	}
	if err := s.moveAttachedAgent(ctx, input, process, now, id); err != nil {
		return sessionAgent{}, false, err
	}
	return sessionAgent{ID: id, Label: input.Label}, repoint, nil
}

// moveAttachedAgent moves an attached agent to the caller's host and process where either differs from its record.
func (s *Store) moveAttachedAgent(ctx context.Context, input types.SessionAgentInput, process orchd.HostedProcess, now int64, id types.AgentId) error {
	// A session that registers from another host moved there: its host row closes as the next opens, and
	// what named a place on the old machine goes with it.
	location, err := agentHostOf(ctx, s.db, id)
	if err != nil {
		return err
	}
	if location.Host != process.Host {
		if err := relocate(ctx, s.db, id, now, process.Host, input.Cwd); err != nil {
			return err
		}
	}
	// The session outlives any one process instance. A superseded instance closes as the current one
	// opens; the same instance registered again keeps its open interval.
	open, err := openProcessIn(ctx, s.db, id)
	if err != nil {
		return err
	}
	if open == nil || open.Host != process.Host || open.Pid != process.Pid || open.StartToken != process.StartToken {
		return recordCallerProcess(ctx, s.db, id, now, process)
	}
	return nil
}

// startSessionAgent registers a session as a new agent, under the agent that spawned it when one did.
func (s *Store) startSessionAgent(ctx context.Context, input types.SessionAgentInput, process orchd.HostedProcess, now int64) (sessionAgent, error) {
	// An ended agent keeps the token it ran under; the session registering again under it is a new agent, so
	// the ended one gives the token up.
	if err := s.releaseEndedSessionToken(ctx, input); err != nil {
		return sessionAgent{}, err
	}
	id, err := shared.MintAgentId()
	if err != nil {
		return sessionAgent{}, err
	}
	parent, err := s.readSpawnerRow(ctx, input)
	if err != nil {
		return sessionAgent{}, err
	}
	row, err := buildNewAgentRow(types.AgentId(id), now, input, parent)
	if err != nil {
		return sessionAgent{}, err
	}
	if err := insertAgentRow(ctx, s.db, row); err != nil {
		return sessionAgent{}, err
	}
	if err := openLocation(ctx, s.db, types.AgentId(id), now, process.Host, input.Cwd); err != nil {
		return sessionAgent{}, err
	}
	if err := recordCallerProcess(ctx, s.db, types.AgentId(id), now, process); err != nil {
		return sessionAgent{}, err
	}
	// Whoever started it holds it, as a spawner holds its spawn.
	if parent != nil {
		if _, err := acquireLease(ctx, s.db, types.AgentId(id), types.OrchId(parent.ID), now); err != nil {
			return sessionAgent{}, err
		}
	}
	return sessionAgent{ID: types.AgentId(id), Label: input.Label}, nil
}

// releaseEndedSessionToken takes the session token away from any ended agent that ran under it.
func (s *Store) releaseEndedSessionToken(ctx context.Context, input types.SessionAgentInput) error {
	if !input.SessionToken.Set {
		return nil
	}
	_, err := s.db.Exec(ctx, stmt("UPDATE "+AgentsTable+" SET session_token = NULL WHERE session_token = ?", input.SessionToken.Value))
	return err
}

// readSpawnerRow reads the agent that spawned the session, or nil when the session was not spawned.
func (s *Store) readSpawnerRow(ctx context.Context, input types.SessionAgentInput) (*types.AgentRow, error) {
	if !input.SpawnedBy.Set || input.SpawnedBy.Value == "" {
		return nil, nil
	}
	return agentByIDIn(ctx, s.db, input.SpawnedBy.Value)
}

// buildNewAgentRow builds the row of a newly registered agent, rooted in its spawner's tree when it has one.
func buildNewAgentRow(id types.AgentId, now int64, input types.SessionAgentInput, parent *types.AgentRow) (AgentsRow, error) {
	var parentID orchd.Optional[string]
	root := id
	if parent != nil {
		parentID = orchd.Some(string(parent.ID))
		root = parent.RootAgentID
	}
	kind, err := registeredKind(input.HarnessID, parentID)
	if err != nil {
		return AgentsRow{}, err
	}
	return AgentsRow{
		ID: string(id), SpawnedBy: parentID, RootAgentID: string(root), HarnessID: string(input.HarnessID),
		Name: string(input.HarnessID) + "-" + string(id[:8]), Label: orchd.Some(input.Label), Kind: string(kind), SessionToken: input.SessionToken, CreatedAt: now,
	}, nil
}

// HostByID returns one registered host, or nil. A row whose os is not a known one is refused.
func (s *Store) HostByID(ctx context.Context, id orchd.HostId) (*orchd.HostIdentity, error) {
	return hostByID(ctx, s.db, id)
}

// hostByID reads one registered host, or nil when it has none.
func hostByID(ctx context.Context, q queryer, id orchd.HostId) (*orchd.HostIdentity, error) {
	return queryRecord(ctx, q, stmt("SELECT "+HostsColumns+" FROM "+HostsTable+" WHERE id = ?", id), ScanHosts, func(row HostsRow) (orchd.HostIdentity, error) {
		if !host.IsHostOsName(orchd.HostOs(row.Os)) {
			return orchd.HostIdentity{}, fmt.Errorf("host %s has an unknown os %s", id, row.Os)
		}
		return orchd.HostIdentity{Id: orchd.HostId(row.ID), Name: row.Name, Os: orchd.HostOs(row.Os)}, nil
	})
}
