package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// The one place the four facts are read back together.
//
// Identity, provenance, ownership and environment stay separate tables so that changing one cannot
// rewrite another. Nothing reassembles them into a second wide row.
//
// Environment is a composition, never a table. Each axis has its own narrow satellite with its own
// since and until; a missing axis is a missing row. The host and directory are the one exception to
// "missing": every agent has an open agent_hosts row, so they are read beside the axes and are never nil.
//
// The fleet is loaded from the store once per Store, one query per table, and held. A read is a
// lookup. A writer that changes an agent calls RefreshAgent, which re-reads that one agent and
// recomposes its view.

// agentHolder is the orch that holds an agent and when it took the agent. It has the shape of the
// heldBy field of orchd.AgentView, which orchd declares inline rather than by name.
type agentHolder = struct {
	OrchId types.OrchId `json:"orchId"`
	Since  float64      `json:"since"`
}

// AgentPane is an agent's pane on this machine: its plexer and that plexer's native handle.
type AgentPane struct {
	Plexer orchd.Optional[string] `json:"plexer"`
	Handle orchd.Optional[string] `json:"handle"`
}

// fleetCache is the fleet a Store holds once a read loads it, and the listeners refreshAgent calls.
type fleetCache struct {
	mu        sync.Mutex
	facts     *fleetFacts
	listeners []func(agentID types.AgentId)
}

// fleetFacts is the whole fleet as the store holds it, kept current by RefreshAgent.
type fleetFacts struct {
	hubs      map[string]AgentsRow
	names     map[string]string
	holders   map[string]agentHolder
	axes      map[types.EnvironmentAxisKey]map[string]string
	locations map[string]types.AgentLocationAxes
	tunings   map[string]policy.AgentTuning
	forms     map[string]orchd.FormId
	endings   map[string]int64
	views     viewIndex
}

// viewIndex is the agent views by agent id, kept in the order each was first set: the order a read lists them in.
// The zero value holds none.
type viewIndex struct {
	order []string
	byID  map[string]orchd.AgentView
}

func (v *viewIndex) set(agentID types.AgentId, view orchd.AgentView) {
	if v.byID == nil {
		v.byID = map[string]orchd.AgentView{}
	}
	if _, held := v.byID[string(agentID)]; !held {
		v.order = append(v.order, string(agentID))
	}
	v.byID[string(agentID)] = view
}

func (v *viewIndex) remove(agentID types.AgentId) {
	if _, held := v.byID[string(agentID)]; !held {
		return
	}
	delete(v.byID, string(agentID))
	for i, id := range v.order {
		if id == string(agentID) {
			v.order = append(v.order[:i], v.order[i+1:]...)
			return
		}
	}
}

func (v *viewIndex) all() []orchd.AgentView {
	views := make([]orchd.AgentView, 0, len(v.order))
	for _, id := range v.order {
		views = append(views, v.byID[id])
	}
	return views
}

// ViewsByID indexes agent views by their id.
func ViewsByID(views []orchd.AgentView) map[string]orchd.AgentView {
	byID := make(map[string]orchd.AgentView, len(views))
	for _, view := range views {
		byID[view.Id] = view
	}
	return byID
}

// environmentAxis is one fact of where an agent runs. fleet reads it for every agent; one reads it for one agent.
type environmentAxis struct {
	key   types.EnvironmentAxisKey
	fleet func(ctx context.Context, s *Store) (map[string]string, error)
	one   func(ctx context.Context, s *Store, agentID types.AgentId) (string, bool, error)
}

// satelliteAxis is an axis whose satellite table holds one value per agent. pair returns the agent a
// row belongs to and the row's value. open limits the axis to the rows with no until.
func satelliteAxis[T any](key types.EnvironmentAxisKey, table, columns string, open bool, scan rowReader[T], pair func(T) (string, string)) environmentAxis {
	fleetQuery := "SELECT " + columns + " FROM " + table
	oneQuery := "SELECT " + columns + " FROM " + table + " WHERE agent_id = ?"
	if open {
		fleetQuery += " WHERE until IS NULL"
		oneQuery += " AND until IS NULL"
	}
	return environmentAxis{
		key: key,
		fleet: func(ctx context.Context, s *Store) (map[string]string, error) {
			return queryMap(ctx, s.db, stmt(fleetQuery), scan, pair)
		},
		one: func(ctx context.Context, s *Store, agentID types.AgentId) (string, bool, error) {
			row, found, err := queryRow(ctx, s.db, stmt(oneQuery, agentID), scan)
			if err != nil || !found {
				return "", false, err
			}
			_, value := pair(row)
			return value, true, nil
		},
	}
}

// environmentAxes are the axes of an agent's environment. Adding an axis is one satellite here and one field on AgentEnvironment.
var environmentAxes = []environmentAxis{
	satelliteAxis("plexer", AgentPlexersTable, AgentPlexersColumns, false, ScanAgentPlexers,
		func(row AgentPlexersRow) (string, string) { return row.AgentID, row.PlexerID }),
	satelliteAxis("handle", AgentHandlesTable, AgentHandlesColumns, true, ScanAgentHandles,
		func(row AgentHandlesRow) (string, string) { return row.AgentID, row.Handle }),
	satelliteAxis("space", AgentSpacesTable, AgentSpacesColumns, true, ScanAgentSpaces,
		func(row AgentSpacesRow) (string, string) { return row.AgentID, row.SpaceID }),
	satelliteAxis("worktree", AgentWorktreesTable, AgentWorktreesColumns, false, ScanAgentWorktrees,
		func(row AgentWorktreesRow) (string, string) { return row.AgentID, row.Path }),
	satelliteAxis("branch", AgentWorktreesTable, AgentWorktreesColumns, false, ScanAgentWorktrees,
		func(row AgentWorktreesRow) (string, string) { return row.AgentID, row.Branch }),
	satelliteAxis("worktreeBase", AgentWorktreesTable, AgentWorktreesColumns, false, ScanAgentWorktrees,
		func(row AgentWorktreesRow) (string, string) { return row.AgentID, row.Base }),
	satelliteAxis("worktreeProvider", AgentWorktreesTable, AgentWorktreesColumns, false, ScanAgentWorktrees,
		func(row AgentWorktreesRow) (string, string) { return row.AgentID, row.Provider }),
}

// queryRows reads every row of query through q, a store connection or a transaction, each one scanned by
// scan. Every read of many rows goes through it. No rows is an empty slice, never nil, so it encodes as [].
func queryRows[T any](ctx context.Context, q queryer, query statement, scan rowReader[T]) (out []T, err error) {
	rows, err := q.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	out = []T{}
	for rows.Next() {
		row, err := scan(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// queryColumn returns the one column a query selects, one value per row.
func queryColumn[T any](ctx context.Context, q queryer, query statement) ([]T, error) {
	return queryRows(ctx, q, query, func(scan scanRow) (T, error) {
		var value T
		err := scan(&value)
		return value, err
	})
}

// queryRow reads the one row of query through q, a store connection or a transaction, scanned by scan,
// and reports whether the query returned one. Every read of one row goes through it.
func queryRow[T any](ctx context.Context, q queryer, query statement, scan rowReader[T]) (T, bool, error) {
	var zero T
	row, err := scan(q.QueryRow(ctx, query))
	if errors.Is(err, sql.ErrNoRows) {
		return zero, false, nil
	}
	if err != nil {
		return zero, false, err
	}
	return row, true, nil
}

// queryMap reads query's rows through q into a map, each row giving one entry by entry. A later row
// with the same key replaces an earlier one.
func queryMap[T any, K comparable, V any](ctx context.Context, q queryer, query statement, scan rowReader[T], entry func(T) (K, V)) (map[K]V, error) {
	rows, err := queryRows(ctx, q, query, scan)
	if err != nil {
		return nil, err
	}
	out := make(map[K]V, len(rows))
	for _, row := range rows {
		key, value := entry(row)
		out[key] = value
	}
	return out, nil
}

// queryRecords reads query's rows through q and makes each a record by convert, in order.
func queryRecords[T, R any](ctx context.Context, q queryer, query statement, scan rowReader[T], convert func(T) (R, error)) ([]R, error) {
	rows, err := queryRows(ctx, q, query, scan)
	if err != nil {
		return nil, err
	}
	out := make([]R, 0, len(rows))
	for _, row := range rows {
		record, err := convert(row)
		if err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, nil
}

// queryRecord reads the one row of query through q and makes it a record by convert: nil when the
// query returns no row.
func queryRecord[T, R any](ctx context.Context, q queryer, query statement, scan rowReader[T], convert func(T) (R, error)) (*R, error) {
	row, found, err := queryRow(ctx, q, query, scan)
	if err != nil || !found {
		return nil, err
	}
	record, err := convert(row)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// scanInto is a scan for a T whose columns fields names, in select order.
func scanInto[T any](fields func(row *T) cells) rowReader[T] {
	return func(scan scanRow) (T, error) {
		var row T
		err := scan(fields(&row)...)
		return row, err
	}
}

// scanValue scans a row of one column: the scan queryRows and queryRow take for a query that selects one
// value, such as queryRows(ctx, q, stmt("SELECT id FROM ...", args...), scanValue[string]).
func scanValue[T any](scan scanRow) (T, error) {
	var value T
	err := scan(&value)
	return value, err
}

// OnAgentRefreshed registers a listener that RefreshAgent calls with the agent's id, after it has
// refreshed that agent. Registering the same function twice calls it twice.
func (s *Store) OnAgentRefreshed(listener func(agentID types.AgentId)) {
	s.fleet.mu.Lock()
	defer s.fleet.mu.Unlock()
	s.fleet.listeners = append(s.fleet.listeners, listener)
}

// RefreshAgent re-reads one agent from the store and recomposes its view, and the views of the agents
// it spawned. It does nothing to a fleet that is not loaded yet, since that load reads the agent fresh.
// Inside a unit of work the refresh lands in the unit's own copy of the fleet, so reads in the unit see the
// unit's writes and no other reader sees them before the commit. The refresh listeners are called after the
// refresh, and for a unit after its outermost commit; a unit that rolls back calls none.
func (s *Store) RefreshAgent(ctx context.Context, agentID types.AgentId) error {
	if err := s.refreshHeld(ctx, agentID); err != nil {
		return err
	}
	return s.afterUnit(ctx, func(context.Context) error {
		s.fleet.mu.Lock()
		listeners := append([]func(agentID types.AgentId){}, s.fleet.listeners...)
		s.fleet.mu.Unlock()
		for _, listener := range listeners {
			listener(agentID)
		}
		return nil
	})
}

func (s *Store) refreshHeld(ctx context.Context, agentID types.AgentId) error {
	open, err := s.fleetGate(ctx)
	if err != nil {
		return err
	}
	s.fleet.mu.Lock()
	defer s.fleet.mu.Unlock()
	facts := s.fleet.facts
	if open != nil {
		facts = open.ownFleet(s.fleet.facts)
	}
	if facts == nil {
		return nil
	}
	found, err := s.refreshHub(ctx, facts, agentID)
	if err != nil {
		return err
	}
	if found {
		return facts.recomposeChildren(agentID)
	}
	return nil
}

// fleetGate is the unit of work ctx carries, or nil. A call with no unit waits for an open one first, so it
// never holds the fleet lock while it waits on a unit whose body wants that lock.
func (s *Store) fleetGate(ctx context.Context) (*unit, error) {
	if open := s.unitOf(ctx); open != nil {
		return open, nil
	}
	return nil, s.waitForUnit(ctx)
}

// withFleet runs read over the fleet this store holds, loading the fleet first when none is held. A read
// inside a unit of work sees the unit's own copy of the fleet once the unit has refreshed an agent.
func (s *Store) withFleet(ctx context.Context, read func(facts *fleetFacts) error) error {
	if open := s.unitOf(ctx); open != nil {
		s.fleet.mu.Lock()
		defer s.fleet.mu.Unlock()
		return s.readInUnit(ctx, open, read)
	}
	s.fleet.mu.Lock()
	if facts := s.fleet.facts; facts != nil {
		defer s.fleet.mu.Unlock()
		return read(facts)
	}
	s.fleet.mu.Unlock()
	// Loading reads the store, so it waits for an open unit first, before it takes the fleet lock.
	if err := s.waitForUnit(ctx); err != nil {
		return err
	}
	s.fleet.mu.Lock()
	defer s.fleet.mu.Unlock()
	if s.fleet.facts == nil {
		facts, err := loadFleet(ctx, s)
		if err != nil {
			return err
		}
		s.fleet.facts = facts
	}
	return read(s.fleet.facts)
}

// readInUnit reads the unit's copy of the fleet, else the shared fleet. A fleet loaded inside the unit sees the
// unit's uncommitted rows, so it stays the unit's until the commit.
func (s *Store) readInUnit(ctx context.Context, open *unit, read func(facts *fleetFacts) error) error {
	switch {
	case open.facts != nil:
		return read(open.facts)
	case s.fleet.facts != nil:
		return read(s.fleet.facts)
	}
	facts, err := loadFleet(ctx, s)
	if err != nil {
		return err
	}
	open.facts = facts
	return read(facts)
}

// AgentView returns one agent's view, or nil when the store holds no such agent.
func (s *Store) AgentView(ctx context.Context, agentID types.AgentId) (*orchd.AgentView, error) {
	var found *orchd.AgentView
	err := s.withFleet(ctx, func(facts *fleetFacts) error {
		if view, ok := facts.views.byID[string(agentID)]; ok {
			found = &view
		}
		return nil
	})
	return found, err
}

// AgentViews returns every agent's view, in the order the agents were created.
func (s *Store) AgentViews(ctx context.Context) ([]orchd.AgentView, error) {
	var views []orchd.AgentView
	err := s.withFleet(ctx, func(facts *fleetFacts) error {
		views = facts.views.all()
		return nil
	})
	return views, err
}

// AgentViewIndex returns every agent's view by agent id.
func (s *Store) AgentViewIndex(ctx context.Context) (map[string]orchd.AgentView, error) {
	index := map[string]orchd.AgentView{}
	err := s.withFleet(ctx, func(facts *fleetFacts) error {
		for id, view := range facts.views.byID {
			index[id] = view
		}
		return nil
	})
	return index, err
}

// LiveAgentViews returns the views of the agents that have not ended.
func (s *Store) LiveAgentViews(ctx context.Context) ([]orchd.AgentView, error) {
	views, err := s.AgentViews(ctx)
	if err != nil {
		return nil, err
	}
	live := []orchd.AgentView{}
	for _, view := range views {
		if !view.EndedAt.Set {
			live = append(live, view)
		}
	}
	return live, nil
}

// LiveViews returns the views in index that have not ended, by agent id.
func LiveViews(index map[string]orchd.AgentView) map[string]orchd.AgentView {
	live := map[string]orchd.AgentView{}
	for id, view := range index {
		if !view.EndedAt.Set {
			live[id] = view
		}
	}
	return live
}

// EnvironmentOf returns where an agent runs. An agent with no open agent_hosts row is an error: the
// store is corrupt, and the agent must be reaped or the store rebuilt.
func (s *Store) EnvironmentOf(ctx context.Context, agentID types.AgentId) (orchd.AgentEnvironment, error) {
	var environment orchd.AgentEnvironment
	err := s.withFleet(ctx, func(facts *fleetFacts) error {
		composed, err := facts.environmentOf(agentID)
		environment = composed
		return err
	})
	return environment, err
}

// PaneOf returns an agent's pane on this machine: its plexer and that plexer's native handle.
func (s *Store) PaneOf(ctx context.Context, agent types.HereAgent) (AgentPane, error) {
	environment, err := s.EnvironmentOf(ctx, agent.ID)
	if err != nil {
		return AgentPane{}, err
	}
	return AgentPane{Plexer: environment.Plexer, Handle: environment.Handle}, nil
}

// HolderOf returns the orch that holds an agent, or nil when no orch holds it.
func (s *Store) HolderOf(ctx context.Context, agentID types.AgentId) (*agentHolder, error) {
	var holder *agentHolder
	err := s.withFleet(ctx, func(facts *fleetFacts) error {
		if held, ok := facts.holders[string(agentID)]; ok {
			holder = &held
		}
		return nil
	})
	return holder, err
}

// loadFleet reads the whole fleet, one query per table, and composes every agent's view.
func loadFleet(ctx context.Context, s *Store) (*fleetFacts, error) {
	hubs, err := queryRows(ctx, s.db, stmt("SELECT "+AgentsColumns+" FROM "+AgentsTable+" ORDER BY created_at ASC, id ASC"), ScanAgents)
	if err != nil {
		return nil, err
	}
	names, err := s.spawnerNames(ctx, hubs)
	if err != nil {
		return nil, err
	}
	holders, err := s.currentHolders(ctx)
	if err != nil {
		return nil, err
	}
	axes, err := s.readAxes(ctx)
	if err != nil {
		return nil, err
	}
	locations, err := s.readLocations(ctx, nil)
	if err != nil {
		return nil, err
	}
	tunings, err := s.currentTunings(ctx)
	if err != nil {
		return nil, err
	}
	forms, err := s.currentForms(ctx)
	if err != nil {
		return nil, err
	}
	endings, err := s.currentEndings(ctx)
	if err != nil {
		return nil, err
	}
	facts := &fleetFacts{
		hubs:      make(map[string]AgentsRow, len(hubs)),
		names:     names,
		holders:   holders,
		axes:      axes,
		locations: locations,
		tunings:   tunings,
		forms:     forms,
		endings:   endings,
	}
	for _, hub := range hubs {
		facts.hubs[hub.ID] = hub
	}
	for _, hub := range hubs {
		view, err := facts.composeView(hub)
		if err != nil {
			return nil, err
		}
		facts.views.set(types.AgentId(hub.ID), view)
	}
	return facts, nil
}

// agentRow reads one agent row, and reports whether the store holds that agent.
func (s *Store) agentRow(ctx context.Context, agentID types.AgentId) (AgentsRow, bool, error) {
	return queryRow(ctx, s.db, stmt("SELECT "+AgentsColumns+" FROM "+AgentsTable+" WHERE id = ?", agentID), ScanAgents)
}

// spawnerNames returns the name of every agent in hubs and of every agent one of them was spawned by.
func (s *Store) spawnerNames(ctx context.Context, hubs []AgentsRow) (map[string]string, error) {
	names := make(map[string]string, len(hubs))
	for _, hub := range hubs {
		names[hub.ID] = hub.Name
	}
	for _, hub := range hubs {
		if !hub.SpawnedBy.Set {
			continue
		}
		if _, known := names[hub.SpawnedBy.Value]; known {
			continue
		}
		spawner, found, err := s.agentRow(ctx, types.AgentId(hub.SpawnedBy.Value))
		if err != nil {
			return nil, err
		}
		if found {
			names[hub.SpawnedBy.Value] = spawner.Name
		}
	}
	return names, nil
}

func leaseHolder(row AgentLeasesRow) agentHolder {
	return agentHolder{OrchId: types.OrchId(row.OrchID), Since: float64(row.Since)}
}

// currentHolders returns the orch holding each held agent.
func (s *Store) currentHolders(ctx context.Context) (map[string]agentHolder, error) {
	return queryMap(ctx, s.db, stmt("SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE until IS NULL"), ScanAgentLeases, func(row AgentLeasesRow) (string, agentHolder) {
		return row.AgentID, leaseHolder(row)
	})
}

// readAxes reads every environment axis for every agent.
func (s *Store) readAxes(ctx context.Context) (map[types.EnvironmentAxisKey]map[string]string, error) {
	axes := make(map[types.EnvironmentAxisKey]map[string]string, len(environmentAxes))
	for _, axis := range environmentAxes {
		values, err := axis.fleet(ctx, s)
		if err != nil {
			return nil, err
		}
		axes[axis.key] = values
	}
	return axes, nil
}

// readLocations returns each agent's open agent_hosts row with its host's identity. agentID narrows
// the read to one agent. An agent whose host row is missing has no location, as a join would drop it.
func (s *Store) readLocations(ctx context.Context, agentID *types.AgentId) (map[string]types.AgentLocationAxes, error) {
	query := stmt("SELECT " + AgentHostsColumns + " FROM " + AgentHostsTable + " WHERE until IS NULL")
	if agentID != nil {
		query = query.and(" AND agent_id = ?", *agentID)
	}
	rows, err := queryRows(ctx, s.db, query, ScanAgentHosts)
	if err != nil {
		return nil, err
	}
	hostRows, err := queryRows(ctx, s.db, stmt("SELECT "+HostsColumns+" FROM "+HostsTable), ScanHosts)
	if err != nil {
		return nil, err
	}
	hosts := make(map[string]HostsRow, len(hostRows))
	for _, host := range hostRows {
		hosts[host.ID] = host
	}
	locations := make(map[string]types.AgentLocationAxes, len(rows))
	for _, row := range rows {
		host, known := hosts[row.HostID]
		if !known {
			continue
		}
		if !orchd.HostOs(host.Os).Valid() {
			return nil, fmt.Errorf("host %s has an unknown os %s", host.ID, host.Os)
		}
		locations[row.AgentID] = types.AgentLocationAxes{
			Host: orchd.HostIdentity{Id: orchd.HostId(host.ID), Name: host.Name, Os: orchd.HostOs(host.Os)},
			Cwd:  row.Cwd,
		}
	}
	return locations, nil
}

func tuningOf(row AgentTuningsRow) policy.AgentTuning {
	model := row.Model
	return policy.AgentTuning{Model: orchd.Some(model), Thinking: row.Thinking}
}

// currentTunings returns the open tuning of each tuned agent.
func (s *Store) currentTunings(ctx context.Context) (map[string]policy.AgentTuning, error) {
	return queryMap(ctx, s.db, stmt("SELECT "+AgentTuningsColumns+" FROM "+AgentTuningsTable+" WHERE until IS NULL"), ScanAgentTunings, func(row AgentTuningsRow) (string, policy.AgentTuning) {
		return row.AgentID, tuningOf(row)
	})
}

// currentForms returns the open form of each agent whose form is one orch knows.
func (s *Store) currentForms(ctx context.Context) (map[string]orchd.FormId, error) {
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+AgentFormsColumns+" FROM "+AgentFormsTable+" WHERE until IS NULL"), ScanAgentForms)
	if err != nil {
		return nil, err
	}
	forms := make(map[string]orchd.FormId, len(rows))
	for _, row := range rows {
		if form := orchd.FormId(row.Form); form.Valid() {
			forms[row.AgentID] = form
		}
	}
	return forms, nil
}

// currentEndings returns when each ended agent ended.
func (s *Store) currentEndings(ctx context.Context) (map[string]int64, error) {
	return queryMap(ctx, s.db, stmt("SELECT "+AgentEndingsColumns+" FROM "+AgentEndingsTable), ScanAgentEndings, func(row AgentEndingsRow) (string, int64) {
		return row.AgentID, row.EndedAt
	})
}

// environmentOf composes an agent's environment from the fleet's axes and its location.
func (f *fleetFacts) environmentOf(agentID types.AgentId) (orchd.AgentEnvironment, error) {
	value := func(key types.EnvironmentAxisKey) orchd.Optional[string] {
		v, ok := f.axes[key][string(agentID)]
		return orchd.Maybe(v, ok)
	}
	location, ok := f.locations[string(agentID)]
	if !ok {
		return orchd.AgentEnvironment{}, fmt.Errorf("orch: agent %s has no open host row: the store is corrupt. Reap the agent or rebuild the store.", agentID)
	}
	return orchd.AgentEnvironment{
		Plexer:           value("plexer"),
		Handle:           value("handle"),
		Space:            value("space"),
		Worktree:         value("worktree"),
		Branch:           value("branch"),
		WorktreeBase:     value("worktreeBase"),
		WorktreeProvider: value("worktreeProvider"),
		Host:             location.Host,
		Cwd:              location.Cwd,
	}, nil
}

// composeView builds one agent's view from its own row and the fleet's facts about it.
func (f *fleetFacts) composeView(hub AgentsRow) (orchd.AgentView, error) {
	environment, err := f.environmentOf(types.AgentId(hub.ID))
	if err != nil {
		return orchd.AgentView{}, err
	}
	view := orchd.AgentView{
		Id:          hub.ID,
		Name:        hub.Name,
		Label:       hub.Label,
		HarnessId:   hub.HarnessID,
		CreatedAt:   float64(hub.CreatedAt),
		Kind:        orchd.CallerKind(hub.Kind),
		SpawnedBy:   hub.SpawnedBy,
		RootAgentId: hub.RootAgentID,
	}
	if hub.SpawnedBy.Set {
		if name, ok := f.names[hub.SpawnedBy.Value]; ok {
			view.SpawnedByName = orchd.Some(name)
		}
	}
	if holder, ok := f.holders[hub.ID]; ok {
		view.HeldBy = &orchd.AgentHolder{OrchId: string(holder.OrchId), Since: holder.Since}
	}
	view.Environment.Plexer = environment.Plexer
	view.Environment.Handle = environment.Handle
	view.Environment.Space = environment.Space
	view.Environment.Worktree = environment.Worktree
	view.Environment.Branch = environment.Branch
	view.Environment.WorktreeBase = environment.WorktreeBase
	view.Environment.WorktreeProvider = environment.WorktreeProvider
	view.Environment.Host = environment.Host
	view.Environment.Cwd = environment.Cwd
	tuning, ok := f.tunings[hub.ID]
	if !ok {
		tuning = policy.AgentTuning{}
	}
	view.Tuning.Model = tuning.Model
	view.Tuning.Thinking = tuning.Thinking
	if form, ok := f.forms[hub.ID]; ok {
		view.Form = orchd.Some(form)
	}
	if endedAt, ok := f.endings[hub.ID]; ok {
		ended := float64(endedAt)
		view.EndedAt = orchd.Some(ended)
	}
	return view, nil
}

// recomposeChildren recomposes the view of every agent spawned by agentID.
func (f *fleetFacts) recomposeChildren(agentID types.AgentId) error {
	for _, child := range f.hubs {
		if !child.SpawnedBy.Set || child.SpawnedBy.Value != string(agentID) {
			continue
		}
		view, err := f.composeView(child)
		if err != nil {
			return err
		}
		f.views.set(types.AgentId(child.ID), view)
	}
	return nil
}

// drop removes an agent that the store no longer holds from every fact, and recomposes its children.
func (f *fleetFacts) drop(agentID types.AgentId) error {
	delete(f.hubs, string(agentID))
	delete(f.names, string(agentID))
	delete(f.holders, string(agentID))
	delete(f.tunings, string(agentID))
	delete(f.forms, string(agentID))
	delete(f.endings, string(agentID))
	delete(f.locations, string(agentID))
	for _, values := range f.axes {
		delete(values, string(agentID))
	}
	f.views.remove(agentID)
	return f.recomposeChildren(agentID)
}

// refreshHub re-reads one agent's row, and reports whether the store still holds that agent.
func (s *Store) refreshHub(ctx context.Context, facts *fleetFacts, agentID types.AgentId) (bool, error) {
	hub, found, err := s.agentRow(ctx, agentID)
	if err != nil {
		return false, err
	}
	if !found {
		return false, facts.drop(agentID)
	}
	facts.hubs[string(agentID)] = hub
	facts.names[string(agentID)] = hub.Name
	if hub.SpawnedBy.Set {
		if _, known := facts.names[hub.SpawnedBy.Value]; !known {
			spawner, found, err := s.agentRow(ctx, types.AgentId(hub.SpawnedBy.Value))
			if err != nil {
				return false, err
			}
			if found {
				facts.names[hub.SpawnedBy.Value] = spawner.Name
			}
		}
	}
	if err := s.refreshSatellites(ctx, facts, agentID); err != nil {
		return false, err
	}
	view, err := facts.composeView(hub)
	if err != nil {
		return false, err
	}
	facts.views.set(agentID, view)
	return true, nil
}

// refreshSatellites re-reads every fact one agent has in a satellite table, and the location.
func (s *Store) refreshSatellites(ctx context.Context, facts *fleetFacts, agentID types.AgentId) error {
	if err := s.refreshLeaseFact(ctx, facts, agentID); err != nil {
		return err
	}
	if err := s.refreshLocationFact(ctx, facts, agentID); err != nil {
		return err
	}
	if err := s.refreshAxisFacts(ctx, facts, agentID); err != nil {
		return err
	}
	if err := s.refreshTuningFact(ctx, facts, agentID); err != nil {
		return err
	}
	if err := s.refreshFormFact(ctx, facts, agentID); err != nil {
		return err
	}
	return s.refreshEndingFact(ctx, facts, agentID)
}

// refreshFact re-reads one satellite fact and updates its index.
func refreshFact[T any, V any](ctx context.Context, s *Store, facts map[string]V, agentID types.AgentId, query statement, scan rowReader[T], value func(T) (V, bool)) error {
	row, found, err := queryRow(ctx, s.db, query, scan)
	if err != nil {
		return err
	}
	if found {
		fact, keep := value(row)
		if keep {
			facts[string(agentID)] = fact
			return nil
		}
	}
	delete(facts, string(agentID))
	return nil
}

// refreshLeaseFact re-reads the open lease holder of one agent.
func (s *Store) refreshLeaseFact(ctx context.Context, facts *fleetFacts, agent types.AgentId) error {
	return refreshFact(ctx, s, facts.holders, agent, stmt("SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE agent_id = ? AND until IS NULL", agent), ScanAgentLeases, func(row AgentLeasesRow) (agentHolder, bool) {
		return leaseHolder(row), true
	})
}

// refreshLocationFact re-reads the location of one agent.
func (s *Store) refreshLocationFact(ctx context.Context, facts *fleetFacts, agent types.AgentId) error {
	agentID := string(agent)
	locations, err := s.readLocations(ctx, (*types.AgentId)(&agentID))
	if err != nil {
		return err
	}
	if location, ok := locations[agentID]; ok {
		facts.locations[agentID] = location
	} else {
		delete(facts.locations, agentID)
	}
	return nil
}

// refreshAxisFacts re-reads every environment axis value of one agent.
func (s *Store) refreshAxisFacts(ctx context.Context, facts *fleetFacts, agent types.AgentId) error {
	agentID := string(agent)
	for _, axis := range environmentAxes {
		value, found, err := axis.one(ctx, s, types.AgentId(agentID))
		if err != nil {
			return err
		}
		if found {
			facts.axes[axis.key][agentID] = value
		} else {
			delete(facts.axes[axis.key], agentID)
		}
	}
	return nil
}

// refreshTuningFact re-reads the open tuning of one agent.
func (s *Store) refreshTuningFact(ctx context.Context, facts *fleetFacts, agent types.AgentId) error {
	return refreshFact(ctx, s, facts.tunings, agent, stmt("SELECT "+AgentTuningsColumns+" FROM "+AgentTuningsTable+" WHERE agent_id = ? AND until IS NULL", agent), ScanAgentTunings, func(row AgentTuningsRow) (policy.AgentTuning, bool) {
		return tuningOf(row), true
	})
}

// refreshFormFact re-reads the open form of one agent.
func (s *Store) refreshFormFact(ctx context.Context, facts *fleetFacts, agent types.AgentId) error {
	return refreshFact(ctx, s, facts.forms, agent, stmt("SELECT "+AgentFormsColumns+" FROM "+AgentFormsTable+" WHERE agent_id = ? AND until IS NULL", agent), ScanAgentForms, func(row AgentFormsRow) (orchd.FormId, bool) {
		form := orchd.FormId(row.Form)
		return form, form.Valid()
	})
}

// refreshEndingFact re-reads the ending of one agent.
func (s *Store) refreshEndingFact(ctx context.Context, facts *fleetFacts, agent types.AgentId) error {
	return refreshFact(ctx, s, facts.endings, agent, stmt("SELECT "+AgentEndingsColumns+" FROM "+AgentEndingsTable+" WHERE agent_id = ?", agent), ScanAgentEndings, func(row AgentEndingsRow) (int64, bool) {
		return row.EndedAt, true
	})
}

// clone is a copy of the fleet whose maps can change without changing f's.
func (f *fleetFacts) clone() *fleetFacts {
	copied := &fleetFacts{
		hubs:      maps.Clone(f.hubs),
		names:     maps.Clone(f.names),
		holders:   maps.Clone(f.holders),
		axes:      make(map[types.EnvironmentAxisKey]map[string]string, len(f.axes)),
		locations: maps.Clone(f.locations),
		tunings:   maps.Clone(f.tunings),
		forms:     maps.Clone(f.forms),
		endings:   maps.Clone(f.endings),
		views:     viewIndex{order: slices.Clone(f.views.order), byID: maps.Clone(f.views.byID)},
	}
	for key, values := range f.axes {
		copied.axes[key] = maps.Clone(values)
	}
	return copied
}
