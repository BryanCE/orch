package store

import (
	"context"
	"database/sql"
	"errors"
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

// HandleRow is one agent_handles row: the place an agent occupies in its plexer over an interval.
type HandleRow struct {
	AgentID string `json:"agentId"`
	Since   int64  `json:"since"`
	Until   *int64 `json:"until"`
	Handle  string `json:"handle"`
}

// AgentSpaceRow is one agent_spaces row: the space an agent is in over an interval.
type AgentSpaceRow struct {
	AgentID string `json:"agentId"`
	Since   int64  `json:"since"`
	Until   *int64 `json:"until"`
	SpaceID string `json:"spaceId"`
}

// TuningRow is one agent_tunings row: the model and thinking level an agent runs with over an interval.
type TuningRow struct {
	AgentID  string  `json:"agentId"`
	Since    int64   `json:"since"`
	Until    *int64  `json:"until"`
	Model    string  `json:"model"`
	Thinking *string `json:"thinking"`
}

// processRow is one agent_processes row, with the host its agent's open agent_hosts row names.
type processRow struct {
	agentID    string
	host       orchd.HostId
	pid        int64
	startToken *string
	since      int64
}

// processesQuery selects every open process with the host of its agent's open agent_hosts row. A caller adds
// the filter it needs after it.
const processesQuery = "SELECT p.agent_id, h.host_id, p.pid, p.start_token, p.since FROM " + AgentProcessesTable + " p" +
	" INNER JOIN " + AgentHostsTable + " h ON h.agent_id = p.agent_id AND h.until IS NULL WHERE p.until IS NULL"

func scanProcessRow(scan func(dest ...any) error) (processRow, error) {
	var row processRow
	err := scan(&row.agentID, &row.host, &row.pid, &row.startToken, &row.since)
	return row, err
}

// closeOpen closes the open row of table for agentID and answers the instant it closed at, which is where
// the next row opens. until > since forbids closing a row at its own start, so a row opened this same
// millisecond closes one later.
func closeOpen(ctx context.Context, tx *sql.Tx, table, agentID string, now int64) (int64, error) {
	var since int64
	err := tx.QueryRowContext(ctx, "SELECT since FROM "+table+" WHERE agent_id = ? AND until IS NULL", agentID).Scan(&since)
	if errors.Is(err, sql.ErrNoRows) {
		return now, nil
	}
	if err != nil {
		return 0, err
	}
	closesAt := max(now, since+1)
	if _, err := tx.ExecContext(ctx, "UPDATE "+table+" SET until = ? WHERE agent_id = ? AND until IS NULL", closesAt, agentID); err != nil {
		return 0, err
	}
	return closesAt, nil
}

// openNext closes the open row of a one-value interval table for agentID, and opens the next row with
// value in column. The next row opens where the closed one closed.
func openNext(ctx context.Context, tx *sql.Tx, table, column, agentID string, now int64, value any) error {
	since, err := closeOpen(ctx, tx, table, agentID, now)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO "+table+" (agent_id, since, until, "+column+") VALUES (?, ?, NULL, ?)", agentID, since, value)
	return err
}

// locationOf is an agent_hosts row as a location: the host it names, its directory and since when.
func locationOf(row AgentHostsRow) types.AgentLocation {
	return types.AgentLocation{Host: row.HostID, Cwd: row.Cwd, Since: row.Since}
}

// openLocationOf returns agentID's open agent_hosts row as a location, or nil when it has none.
func openLocationOf(ctx context.Context, q queryer, agentID string) (*types.AgentLocation, error) {
	row, err := ScanAgentHosts(q.QueryRowContext(ctx, "SELECT "+AgentHostsColumns+" FROM "+AgentHostsTable+" WHERE agent_id = ? AND until IS NULL", agentID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	location := locationOf(row)
	return &location, nil
}

// OpenLocationIn opens an agent's first agent_hosts row: the host it runs on and the directory it runs in
// there, from since.
func OpenLocationIn(ctx context.Context, tx *sql.Tx, agentID string, since int64, host orchd.HostId, cwd string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO "+AgentHostsTable+" (agent_id, since, until, host_id, cwd) VALUES (?, ?, NULL, ?, ?)", agentID, since, host, cwd)
	return err
}

// RelocateIn moves an agent to another host and directory: its open row closes as the next opens. What
// only means something on the machine it was read on goes with the old host: the handle interval closes,
// and the plexer, worktree and project rows go.
func RelocateIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, host orchd.HostId, cwd string) error {
	before, err := openLocationOf(ctx, tx, agentID)
	if err != nil {
		return err
	}
	since, err := closeOpen(ctx, tx, AgentHostsTable, agentID, now)
	if err != nil {
		return err
	}
	if err := OpenLocationIn(ctx, tx, agentID, since, host, cwd); err != nil {
		return err
	}
	if before == nil || before.Host == host {
		return nil
	}
	if _, err := closeOpen(ctx, tx, AgentHandlesTable, agentID, now); err != nil {
		return err
	}
	for _, table := range []string{AgentPlexersTable, AgentWorktreesTable, AgentProjectsTable} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE agent_id = ?", agentID); err != nil {
			return err
		}
	}
	return nil
}

// RecordCallerProcessIn records a registered caller's own process. The process carries the host it runs
// on, and that must be the host the agent's open agent_hosts row names: the row stores no host of its own,
// so a process recorded under the wrong one would read as running where it does not.
func RecordCallerProcessIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, process orchd.HostedProcess) error {
	location, err := openLocationOf(ctx, tx, agentID)
	if err != nil {
		return err
	}
	if location == nil || location.Host != process.Host {
		where := "no host"
		if location != nil {
			where = location.Host
		}
		return fmt.Errorf("process %d runs on host %s, but %s runs on %s", process.Pid, process.Host, agentID, where)
	}
	since, err := closeOpen(ctx, tx, AgentProcessesTable, agentID, now)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO "+AgentProcessesTable+" (agent_id, since, until, pid, start_token) VALUES (?, ?, NULL, ?, ?)", agentID, since, process.Pid, process.StartToken)
	return err
}

// AgentLocation returns where an agent runs: its open agent_hosts row. It is nil only when the store holds
// no open row for the agent.
func (s *Store) AgentLocation(ctx context.Context, agentID string) (*types.AgentLocation, error) {
	return openLocationOf(ctx, s.db, agentID)
}

// AgentLocations returns every agent's open agent_hosts row, by agent id, in one read.
func (s *Store) AgentLocations(ctx context.Context) (map[string]types.AgentLocation, error) {
	rows, err := queryRows(ctx, s, "SELECT "+AgentHostsColumns+" FROM "+AgentHostsTable+" WHERE until IS NULL", nil, ScanAgentHosts)
	if err != nil {
		return nil, err
	}
	locations := make(map[string]types.AgentLocation, len(rows))
	for _, row := range rows {
		locations[row.AgentID] = locationOf(row)
	}
	return locations, nil
}

// RecordProcess records the process an agent this orchd runs runs as.
func (s *Store) RecordProcess(ctx context.Context, agent types.HereAgent, now int64, values types.ProcessInstance) error {
	agentID := string(agent.ID)
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return RecordCallerProcessIn(ctx, tx, agentID, now, orchd.HostedProcess{Host: agent.Host, Pid: values.Pid, StartToken: values.StartToken})
	})
}

// EndProcess ends the open process of an agent this orchd runs.
func (s *Store) EndProcess(ctx context.Context, agent types.HereAgent, now int64) error {
	agentID := string(agent.ID)
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		_, err := closeOpen(ctx, tx, AgentProcessesTable, agentID, now)
		return err
	})
}

// SetHandle sets the place an agent this orchd runs occupies in its plexer. A handle names a pane on this
// machine only, so only an agent here has one.
func (s *Store) SetHandle(ctx context.Context, agent types.HereAgent, now int64, handle string) error {
	agentID := string(agent.ID)
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return SetHandleIn(ctx, tx, agentID, now, handle)
	})
}

// SetHandleIn sets, inside tx, the place an agent occupies in its plexer from now on.
func SetHandleIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, handle string) error {
	return openNext(ctx, tx, AgentHandlesTable, "handle", agentID, now, handle)
}

// SetSpace puts an agent in a space from now on.
func (s *Store) SetSpace(ctx context.Context, agentID string, now int64, spaceID string) error {
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return SetSpaceIn(ctx, tx, agentID, now, spaceID)
	})
}

// SetSpaceIn puts an agent in a space from now on, inside tx.
func SetSpaceIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, spaceID string) error {
	return openNext(ctx, tx, AgentSpacesTable, "space_id", agentID, now, spaceID)
}

// ClearSpace takes an agent out of its space from now on.
func (s *Store) ClearSpace(ctx context.Context, agentID string, now int64) error {
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		_, err := closeOpen(ctx, tx, AgentSpacesTable, agentID, now)
		return err
	})
}

// SetTuning sets the model and thinking level an agent runs with from now on.
func (s *Store) SetTuning(ctx context.Context, agentID string, now int64, values types.TuningValues) error {
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return SetTuningIn(ctx, tx, agentID, now, values)
	})
}

// SetTuningIn sets, inside tx, the model and thinking level an agent runs with from now on.
func SetTuningIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, values types.TuningValues) error {
	since, err := closeOpen(ctx, tx, AgentTuningsTable, agentID, now)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO "+AgentTuningsTable+" (agent_id, since, until, model, thinking) VALUES (?, ?, NULL, ?, ?)", agentID, since, values.Model, values.Thinking)
	return err
}

// SetForm sets the form an agent's harness runs in from now on. A restart in another form closes one row
// and opens the next, and the agent stays the same agent.
func (s *Store) SetForm(ctx context.Context, agentID string, now int64, form types.FormId) error {
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return SetFormIn(ctx, tx, agentID, now, form)
	})
}

// SetFormIn sets, inside tx, the form an agent's harness runs in from now on.
func SetFormIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, form types.FormId) error {
	return openNext(ctx, tx, AgentFormsTable, "form", agentID, now, string(form))
}

// SetAgentPlexer puts an agent this orchd runs in a plexer. An agent is in one plexer for its whole life,
// so a second call refuses. A plexer runs on this machine, so only an agent here is in one.
func (s *Store) SetAgentPlexer(ctx context.Context, agent types.HereAgent, plexerID string) error {
	agentID := string(agent.ID)
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return SetAgentPlexerIn(ctx, tx, agentID, plexerID)
	})
}

// SetAgentPlexerIn puts an agent in a plexer inside tx. It refuses when the agent already has one.
func SetAgentPlexerIn(ctx context.Context, tx *sql.Tx, agentID string, plexerID string) error {
	var existing string
	err := tx.QueryRowContext(ctx, "SELECT agent_id FROM "+AgentPlexersTable+" WHERE agent_id = ?", agentID).Scan(&existing)
	if err == nil {
		return fmt.Errorf("agent %s already has a plexer", agentID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO "+AgentPlexersTable+" (agent_id, plexer_id) VALUES (?, ?)", agentID, plexerID)
	return err
}

// openProcesses returns every open process by agent id, or only agentID's when it is set. Each process
// is joined to its agent's open agent_hosts row: a process runs where its agent runs.
func (s *Store) openProcesses(ctx context.Context, agentID *string) (map[string]StoredProcess, error) {
	query := processesQuery
	var args []any
	if agentID != nil {
		query += " AND p.agent_id = ?"
		args = append(args, *agentID)
	}
	rows, err := queryRows(ctx, s, query, args, scanProcessRow)
	if err != nil {
		return nil, err
	}
	processes := make(map[string]StoredProcess, len(rows))
	for _, row := range rows {
		processes[row.agentID] = StoredProcess{
			HostedProcess: orchd.HostedProcess{Host: row.host, Pid: row.pid, StartToken: row.startToken},
			Since:         row.since,
		}
	}
	return processes, nil
}

// openProcessIn returns agentID's open process, wherever it runs, or nil when it has none. q is the database or a
// transaction, so a writer that reads the process and then writes it does both in one transaction.
func openProcessIn(ctx context.Context, q queryer, agentID string) (*StoredProcess, error) {
	row, err := scanProcessRow(q.QueryRowContext(ctx, processesQuery+" AND p.agent_id = ?", agentID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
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
func (s *Store) processOf(ctx context.Context, agentID string) (*StoredProcess, error) {
	return openProcessIn(ctx, s.db, agentID)
}

// CurrentProcess returns the process an agent this orchd runs runs as now, or nil when it has none.
func (s *Store) CurrentProcess(ctx context.Context, agent types.HereAgent) (*StoredProcess, error) {
	return s.processOf(ctx, string(agent.ID))
}

// CallerProcess returns a registered caller's open process, wherever it runs, or nil when it has none.
func (s *Store) CallerProcess(ctx context.Context, agentID string) (*StoredProcess, error) {
	return s.processOf(ctx, agentID)
}

// CurrentProcesses returns every open process, by agent id, in one read.
func (s *Store) CurrentProcesses(ctx context.Context) (map[string]StoredProcess, error) {
	return s.openProcesses(ctx, nil)
}

// CurrentHandle returns agentID's open handle, or nil when it has none.
func (s *Store) CurrentHandle(ctx context.Context, agentID string) (*HandleRow, error) {
	row, found, err := queryRow(ctx, s, "SELECT "+AgentHandlesColumns+" FROM "+AgentHandlesTable+" WHERE agent_id = ? AND until IS NULL", []any{agentID}, ScanAgentHandles)
	if err != nil || !found {
		return nil, err
	}
	return &HandleRow{AgentID: row.AgentID, Since: row.Since, Until: row.Until, Handle: row.Handle}, nil
}

// CurrentSpace returns agentID's open space, or nil when it has none.
func (s *Store) CurrentSpace(ctx context.Context, agentID string) (*AgentSpaceRow, error) {
	row, found, err := queryRow(ctx, s, "SELECT "+AgentSpacesColumns+" FROM "+AgentSpacesTable+" WHERE agent_id = ? AND until IS NULL", []any{agentID}, ScanAgentSpaces)
	if err != nil || !found {
		return nil, err
	}
	return &AgentSpaceRow{AgentID: row.AgentID, Since: row.Since, Until: row.Until, SpaceID: row.SpaceID}, nil
}

// CurrentTuning returns agentID's open tuning, or nil when it has none.
func (s *Store) CurrentTuning(ctx context.Context, agentID string) (*TuningRow, error) {
	row, found, err := queryRow(ctx, s, "SELECT "+AgentTuningsColumns+" FROM "+AgentTuningsTable+" WHERE agent_id = ? AND until IS NULL", []any{agentID}, ScanAgentTunings)
	if err != nil || !found {
		return nil, err
	}
	return &TuningRow{AgentID: row.AgentID, Since: row.Since, Until: row.Until, Model: row.Model, Thinking: row.Thinking}, nil
}
