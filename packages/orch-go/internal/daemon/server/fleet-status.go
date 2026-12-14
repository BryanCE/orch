// The fleet status orchd answers `orch status` with: one row per agent, from its store.
package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Fleet is the fleet status orchd answers `orch status` with: one row per agent, from its store.
type Fleet struct {
	handle      *store.Handle
	book        *presence.Book
	probe       processidentity.InstanceProbe
	census      *entities.Census
	settings    func() (types.OrchSettings, error)
	packageRoot string
	logger      types.Logger
	now         func() time.Time
}

// NewFleet builds the fleet status over orchd's store, presence and backend census. settings reads the
// current global settings, so an edit counts at the next status. packageRoot is where the harness
// adapters load from; now times the phases of each status.
func NewFleet(handle *store.Handle, book *presence.Book, probe processidentity.InstanceProbe, census *entities.Census, settings func() (types.OrchSettings, error), packageRoot string, logger types.Logger, now func() time.Time) *Fleet {
	return &Fleet{handle: handle, book: book, probe: probe, census: census, settings: settings, packageRoot: packageRoot, logger: logger, now: now}
}

// processLookup returns each agent row's open process, read once on the first row that has one, so a
// fleet with no rows opens no store. Only an agent here has a process here; one on another host is
// placed by that host, and carries whether that host's link is down.
func processLookup(
	ctx context.Context,
	db *store.Store,
	views map[string]orchd.AgentView,
	linked map[orchd.HostId]store.LinkedHost,
) func(agentID string) (*rowProcess, error) {
	var processes map[string]store.StoredProcess
	processesRead := false
	return func(agentID string) (*rowProcess, error) {
		if _, ok := views[agentID]; !ok {
			return nil, nil
		}
		place, err := processplace.PlaceAgentIfAny(ctx, db, agentID, linked)
		if err != nil || place == nil {
			return nil, err
		}
		if processplace.HereOrNull(place) == nil {
			host, err := processplace.HostOfPlace(place)
			if err != nil {
				return nil, err
			}
			offline, err := db.HostOffline(ctx, host)
			if err != nil {
				return nil, err
			}
			process := &rowProcess{}
			if offline != nil {
				process.Offline = &types.HostOffline{LastSeen: offline.LastSeen}
			}
			return process, nil
		}
		if !processesRead {
			read, err := db.CurrentProcesses(ctx)
			if err != nil {
				return nil, err
			}
			processes = read
			processesRead = true
		}
		process := &rowProcess{}
		if stored, ok := processes[agentID]; ok {
			pid := int64(stored.Pid)
			process.Pid = &pid
		}
		return process, nil
	}
}

// Status is the fleet for caller, each row marked with whether a bridge is attached to its agent. It
// logs what each phase of the build spent.
func (fleet *Fleet) Status(ctx context.Context, caller *string) (orchd.FleetStatus, error) {
	clock := NewPhaseClock(func() float64 { return float64(fleet.now().UnixNano()) / float64(time.Millisecond) })
	built, err := fleet.Build(ctx, caller, clock.Lap)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	fleet.logger.Trace("status.phases", clock.LogFields()...)
	rows := make([]orchd.StatusRow, 0, len(built.Rows))
	for _, row := range built.Rows {
		attached := links.LinkAttached(row.Key)
		row.BridgeAttached = &attached
		rows = append(rows, row)
	}
	return orchd.FleetStatus{Names: built.Names, Rows: rows}, nil
}

// Build is the fleet status for caller: one row per agent, with the names every id a row points at
// resolves to. lap marks the end of each phase.
func (fleet *Fleet) Build(ctx context.Context, caller *string, lap func(phase string)) (orchd.FleetStatus, error) {
	db := fleet.handle.Get()
	settings, err := fleet.settings()
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	index, err := db.AgentViewIndex(ctx)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	leaseFacts := agent.FleetLeaseFacts(ctx, fleet.probe, db, index, linked)
	lap("leases")
	views := store.LiveViews(index)
	processOf := processLookup(ctx, db, views, linked)
	lap("index")
	built, err := entities.BuildEntities(ctx, db, fleet.book, settings, fleet.census)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	sorted := entities.SortEntities(built)
	lap("entities")
	asking, err := db.AskingHostNames(ctx)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	questionOf := func(agentID string) (*string, error) {
		pending, err := db.PendingQuestion(ctx, agentID)
		if err != nil || pending == nil {
			return nil, err
		}
		question := pending.Question
		return &question, nil
	}
	askedByOf := func(agentID string) *string {
		name, ok := asking[agentID]
		if !ok {
			return nil
		}
		return &name
	}
	rows := make([]orchd.StatusRow, 0, len(sorted))
	for _, entity := range sorted {
		row, err := statusRowFromEntity(ctx, db, fleet.packageRoot, fleet.book, entity, views, leaseFacts, questionOf, processOf, askedByOf, caller)
		if err != nil {
			return orchd.FleetStatus{}, err
		}
		rows = append(rows, row)
	}
	lap("rows")
	// Names come off the whole index: an ended spawner or holder is still named.
	names := FleetNames(rows, index, settings.Spaces)
	lap("names")
	return orchd.FleetStatus{Names: orchd.FleetNames{Agents: names.Agents, Spaces: names.Spaces}, Rows: rows}, nil
}
