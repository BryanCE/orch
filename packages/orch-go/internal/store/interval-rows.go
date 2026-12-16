package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// StoredProcess is an agent's open process, and since when orch recorded it. The process row carries no
// host of its own: the process runs on the host the agent's open agent_hosts row names.
type StoredProcess struct {
	orchd.HostedProcess
	Since int64 `json:"since"`
}

// handleRow is one agent_handles row: the place an agent occupies in its plexer over an interval.
type handleRow struct {
	AgentID types.AgentId         `json:"agentId"`
	Since   int64                 `json:"since"`
	Until   orchd.Optional[int64] `json:"until"`
	Handle  string                `json:"handle"`
}

// agentSpaceRow is one agent_spaces row: the space an agent is in over an interval.
type agentSpaceRow struct {
	AgentID types.AgentId         `json:"agentId"`
	Since   int64                 `json:"since"`
	Until   orchd.Optional[int64] `json:"until"`
	SpaceID types.SpaceId         `json:"spaceId"`
}

// tuningRow is one agent_tunings row: the model and thinking level an agent runs with over an interval.
type tuningRow struct {
	AgentID  types.AgentId          `json:"agentId"`
	Since    int64                  `json:"since"`
	Until    orchd.Optional[int64]  `json:"until"`
	Model    string                 `json:"model"`
	Thinking orchd.Optional[string] `json:"thinking"`
}

// processRow is one agent_processes row, with the host its agent's open agent_hosts row names.
type processRow struct {
	agentID    types.AgentId
	host       orchd.HostId
	pid        int64
	startToken orchd.Optional[string]
	since      int64
}

// processesQuery selects every open process with the host of its agent's open agent_hosts row. A caller adds
// the filter it needs after it.
const processesQuery = "SELECT p.agent_id, h.host_id, p.pid, p.start_token, p.since FROM " + AgentProcessesTable + " p" +
	" INNER JOIN " + AgentHostsTable + " h ON h.agent_id = p.agent_id AND h.until IS NULL WHERE p.until IS NULL"

func scanProcessRow(scan scanRow) (processRow, error) {
	var row processRow
	var startToken sql.Null[string]
	err := scan(&row.agentID, &row.host, &row.pid, &startToken, &row.since)
	row.startToken = held(startToken)
	return row, err
}

// closeOpen closes the open row of table for agentID and answers the instant it closed at, which is where
// the next row opens. until > since forbids closing a row at its own start, so a row opened this same
// millisecond closes one later.
func closeOpen(ctx context.Context, tx queryer, table string, agentID types.AgentId, now int64) (int64, error) {
	since, found, err := queryRow(ctx, tx, stmt("SELECT since FROM "+table+" WHERE agent_id = ? AND until IS NULL", agentID), scanValue[int64])
	if err != nil {
		return 0, err
	}
	if !found {
		return now, nil
	}
	closesAt := max(now, since+1)
	if _, err := tx.Exec(ctx, stmt("UPDATE "+table+" SET until = ? WHERE agent_id = ? AND until IS NULL", closesAt, agentID)); err != nil {
		return 0, err
	}
	return closesAt, nil
}

// openNext closes agentID's open row of an interval table and opens the next row where it closed. columns
// is the table's column list, which starts with agent_id, since and until; values fill the rest.
func openNext(ctx context.Context, q queryer, table string, columns string, agentID types.AgentId, now int64, values statement) error {
	since, err := closeOpen(ctx, q, table, agentID, now)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, stmt("INSERT INTO "+table+" ("+columns+") VALUES (?, ?, NULL, ", agentID, since).and(values.text+")", values.args...))
	return err
}

// locationOf is an agent_hosts row as a location: the host it names, its directory and since when.
func locationOf(row AgentHostsRow) types.AgentLocation {
	return types.AgentLocation{Host: orchd.HostId(row.HostID), Cwd: row.Cwd, Since: row.Since}
}

// openLocationOf returns agentID's open agent_hosts row as a location, or nil when it has none.
func openLocationOf(ctx context.Context, q queryer, agentID types.AgentId) (*types.AgentLocation, error) {
	return queryRecord(ctx, q, stmt("SELECT "+AgentHostsColumns+" FROM "+AgentHostsTable+" WHERE agent_id = ? AND until IS NULL", agentID), ScanAgentHosts, func(row AgentHostsRow) (types.AgentLocation, error) {
		return locationOf(row), nil
	})
}

// openLocation opens an agent's next agent_hosts row: the host it runs on and the directory it runs in
// there, from now.
func openLocation(ctx context.Context, q queryer, agentID types.AgentId, now int64, host orchd.HostId, cwd string) error {
	return openNext(ctx, q, AgentHostsTable, AgentHostsColumns, agentID, now, tuple(host, cwd))
}

// relocate moves an agent to another host and directory: its open row closes as the next opens. What
// only means something on the machine it was read on goes with the old host: the handle interval closes,
// and the plexer, worktree and project rows go.
func relocate(ctx context.Context, q queryer, agentID types.AgentId, now int64, host orchd.HostId, cwd string) error {
	before, err := openLocationOf(ctx, q, agentID)
	if err != nil {
		return err
	}
	if err := openLocation(ctx, q, agentID, now, host, cwd); err != nil {
		return err
	}
	if before == nil || before.Host == host {
		return nil
	}
	if _, err := closeOpen(ctx, q, AgentHandlesTable, agentID, now); err != nil {
		return err
	}
	for _, table := range []string{AgentPlexersTable, AgentWorktreesTable, AgentProjectsTable} {
		if _, err := q.Exec(ctx, stmt("DELETE FROM "+table+" WHERE agent_id = ?", agentID)); err != nil {
			return err
		}
	}
	return nil
}

// recordCallerProcess records a registered caller's own process. The process carries the host it runs
// on, and that must be the host the agent's open agent_hosts row names: the row stores no host of its own,
// so a process recorded under the wrong one would read as running where it does not.
func recordCallerProcess(ctx context.Context, q queryer, agentID types.AgentId, now int64, process orchd.HostedProcess) error {
	location, err := openLocationOf(ctx, q, agentID)
	if err != nil {
		return err
	}
	if location == nil || location.Host != process.Host {
		where := "no host"
		if location != nil {
			where = string(location.Host)
		}
		return fmt.Errorf("process %d runs on host %s, but %s runs on %s", process.Pid, process.Host, agentID, where)
	}
	return openNext(ctx, q, AgentProcessesTable, AgentProcessesColumns, agentID, now, tuple(process.Pid, nullable(process.StartToken)))
}

// AgentLocation returns where an agent runs: its open agent_hosts row. It is nil only when the store holds
// no open row for the agent.
func (s *Store) AgentLocation(ctx context.Context, agentID types.AgentId) (*types.AgentLocation, error) {
	return openLocationOf(ctx, s.db, agentID)
}

// AgentLocations returns every agent's open agent_hosts row, by agent id, in one read.
func (s *Store) AgentLocations(ctx context.Context) (map[string]types.AgentLocation, error) {
	return queryMap(ctx, s.db, stmt("SELECT "+AgentHostsColumns+" FROM "+AgentHostsTable+" WHERE until IS NULL"), ScanAgentHosts, func(row AgentHostsRow) (string, types.AgentLocation) {
		return row.AgentID, locationOf(row)
	})
}

// RecordProcess records the process an agent this orchd runs runs as.
func (s *Store) RecordProcess(ctx context.Context, agent types.HereAgent, now int64, values types.ProcessInstance) error {
	agentID := agent.ID
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return recordCallerProcess(ctx, s.db, agentID, now, orchd.HostedProcess{Host: agent.Host, Pid: values.Pid, StartToken: values.StartToken})
	})
}

// endProcess ends the open process of an agent this orchd runs.
func (s *Store) endProcess(ctx context.Context, agent types.HereAgent, now int64) error {
	agentID := agent.ID
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		_, err := closeOpen(ctx, s.db, AgentProcessesTable, agentID, now)
		return err
	})
}

// SetHandle sets the place an agent this orchd runs occupies in its plexer. A handle names a pane on this
// machine only, so only an agent here has one.
func (s *Store) SetHandle(ctx context.Context, agent types.HereAgent, now int64, handle string) error {
	agentID := agent.ID
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return setHandle(ctx, s.db, agentID, now, handle)
	})
}

// setHandle sets the place an agent occupies in its plexer from now on.
func setHandle(ctx context.Context, q queryer, agentID types.AgentId, now int64, handle string) error {
	return openNext(ctx, q, AgentHandlesTable, AgentHandlesColumns, agentID, now, tuple(handle))
}

// SetSpace puts an agent in a space from now on.
func (s *Store) SetSpace(ctx context.Context, agentID types.AgentId, now int64, spaceID types.SpaceId) error {
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return setSpace(ctx, s.db, agentID, now, spaceID)
	})
}

// setSpace puts an agent in a space from now on.
func setSpace(ctx context.Context, q queryer, agentID types.AgentId, now int64, spaceID types.SpaceId) error {
	return openNext(ctx, q, AgentSpacesTable, AgentSpacesColumns, agentID, now, tuple(spaceID))
}

// clearSpace takes an agent out of its space from now on.
func (s *Store) clearSpace(ctx context.Context, agentID types.AgentId, now int64) error {
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		_, err := closeOpen(ctx, s.db, AgentSpacesTable, agentID, now)
		return err
	})
}

// SetTuning sets the model and thinking level an agent runs with from now on.
func (s *Store) SetTuning(ctx context.Context, agentID types.AgentId, now int64, values types.TuningValues) error {
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return setTuning(ctx, s.db, agentID, now, values)
	})
}

// setTuning sets the model and thinking level an agent runs with from now on.
func setTuning(ctx context.Context, q queryer, agentID types.AgentId, now int64, values types.TuningValues) error {
	return openNext(ctx, q, AgentTuningsTable, AgentTuningsColumns, agentID, now, tuple(values.Model, nullable(values.Thinking)))
}

// SetForm sets the form an agent's harness runs in from now on. A restart in another form closes one row
// and opens the next, and the agent stays the same agent.
func (s *Store) SetForm(ctx context.Context, agentID types.AgentId, now int64, form types.FormId) error {
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return setForm(ctx, s.db, agentID, now, form)
	})
}

// setForm sets the form an agent's harness runs in from now on.
func setForm(ctx context.Context, q queryer, agentID types.AgentId, now int64, form types.FormId) error {
	return openNext(ctx, q, AgentFormsTable, AgentFormsColumns, agentID, now, tuple(string(form)))
}

// SetAgentPlexer puts an agent this orchd runs in a plexer. An agent is in one plexer for its whole life,
// so a second call refuses. A plexer runs on this machine, so only an agent here is in one.
func (s *Store) SetAgentPlexer(ctx context.Context, agent types.HereAgent, plexerID types.BackendId) error {
	agentID := agent.ID
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return setAgentPlexer(ctx, s.db, agentID, plexerID)
	})
}

// setAgentPlexer puts an agent in a plexer. It refuses when the agent already has one.
func setAgentPlexer(ctx context.Context, q queryer, agentID types.AgentId, plexerID types.BackendId) error {
	_, found, err := queryRow(ctx, q, stmt("SELECT agent_id FROM "+AgentPlexersTable+" WHERE agent_id = ?", agentID), scanValue[string])
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("agent %s already has a plexer", agentID)
	}
	_, err = q.Exec(ctx, stmt("INSERT INTO "+AgentPlexersTable+" (agent_id, plexer_id) VALUES (?, ?)", agentID, plexerID))
	return err
}

// openProcesses returns every open process by agent id, or only agentID's when it is set. Each process
// is joined to its agent's open agent_hosts row: a process runs where its agent runs.
func (s *Store) openProcesses(ctx context.Context, agentID *types.AgentId) (map[string]StoredProcess, error) {
	query := stmt(processesQuery)
	if agentID != nil {
		query = query.and(" AND p.agent_id = ?", *agentID)
	}
	return queryMap(ctx, s.db, query, scanProcessRow, func(row processRow) (string, StoredProcess) {
		return string(row.agentID), StoredProcess{
			HostedProcess: orchd.HostedProcess{Host: row.host, Pid: row.pid, StartToken: row.startToken},
			Since:         row.since,
		}
	})
}

// openProcessIn returns agentID's open process, wherever it runs, or nil when it has none. q is the database or a
// transaction, so a writer that reads the process and then writes it does both in one transaction.
func openProcessIn(ctx context.Context, q queryer, agentID types.AgentId) (*StoredProcess, error) {
	row, found, err := queryRow(ctx, q, stmt(processesQuery+" AND p.agent_id = ?", agentID), scanProcessRow)
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &StoredProcess{
		HostedProcess: orchd.HostedProcess{Host: row.host, Pid: row.pid, StartToken: row.startToken},
		Since:         row.since,
	}, nil
}

// processOf returns agentID's open process, wherever it runs, or nil when it has none.
func (s *Store) processOf(ctx context.Context, agentID types.AgentId) (*StoredProcess, error) {
	return openProcessIn(ctx, s.db, agentID)
}

// CurrentProcess returns the process an agent this orchd runs runs as now, or nil when it has none.
func (s *Store) CurrentProcess(ctx context.Context, agent types.HereAgent) (*StoredProcess, error) {
	return s.processOf(ctx, agent.ID)
}

// CallerProcess returns a registered caller's open process, wherever it runs, or nil when it has none.
func (s *Store) CallerProcess(ctx context.Context, agentID types.AgentId) (*StoredProcess, error) {
	return s.processOf(ctx, agentID)
}

// CurrentProcesses returns every open process, by agent id, in one read.
func (s *Store) CurrentProcesses(ctx context.Context) (map[string]StoredProcess, error) {
	return s.openProcesses(ctx, nil)
}

// openInterval returns agentID's open row of table as mapped gives it, or nil when it has none.
func openInterval[T, R any](ctx context.Context, s *Store, columns string, table string, agentID types.AgentId, scan rowReader[T], mapped func(T) R) (*R, error) {
	return queryRecord(ctx, s.db, stmt("SELECT "+columns+" FROM "+table+" WHERE agent_id = ? AND until IS NULL", agentID), scan, func(row T) (R, error) {
		return mapped(row), nil
	})
}

// handleRowOf is an agent_handles row as the store gives it out.
func handleRowOf(row AgentHandlesRow) handleRow {
	return handleRow{AgentID: types.AgentId(row.AgentID), Since: row.Since, Until: row.Until, Handle: row.Handle}
}

// spaceRowOf is an agent_spaces row as the store gives it out.
func spaceRowOf(row AgentSpacesRow) agentSpaceRow {
	return agentSpaceRow{AgentID: types.AgentId(row.AgentID), Since: row.Since, Until: row.Until, SpaceID: types.SpaceId(row.SpaceID)}
}

// tuningRowOf is an agent_tunings row as the store gives it out.
func tuningRowOf(row AgentTuningsRow) tuningRow {
	return tuningRow{AgentID: types.AgentId(row.AgentID), Since: row.Since, Until: row.Until, Model: row.Model, Thinking: row.Thinking}
}

// currentHandle returns agentID's open handle, or nil when it has none.
func (s *Store) currentHandle(ctx context.Context, agentID types.AgentId) (*handleRow, error) {
	return openInterval(ctx, s, AgentHandlesColumns, AgentHandlesTable, agentID, ScanAgentHandles, handleRowOf)
}

// CurrentSpace returns agentID's open space, or nil when it has none.
func (s *Store) CurrentSpace(ctx context.Context, agentID types.AgentId) (*agentSpaceRow, error) {
	return openInterval(ctx, s, AgentSpacesColumns, AgentSpacesTable, agentID, ScanAgentSpaces, spaceRowOf)
}

// CurrentTuning returns agentID's open tuning, or nil when it has none.
func (s *Store) CurrentTuning(ctx context.Context, agentID types.AgentId) (*tuningRow, error) {
	return openInterval(ctx, s, AgentTuningsColumns, AgentTuningsTable, agentID, ScanAgentTunings, tuningRowOf)
}
