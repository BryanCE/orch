// The fleet status orchd answers `orch status` with: one row per agent, from its store.
package server

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// FleetStatusOptions is what a fleet status build is given besides the store and the settings.
type FleetStatusOptions struct {
	// LeaseFacts are the lease facts already read by the caller; read here when nil.
	LeaseFacts *shared.LeaseFacts
	// Caller is the agent asking, or nil when it is not one.
	Caller *string
	// OnPhase is called as each phase of the build ends, so orchd can log what a slow build spent.
	OnPhase func(phase string)
	// PackageRoot is the installed package directory the harness adapters load from.
	PackageRoot string
	// Presence is the presence orchd holds of the agents in the store.
	Presence *presence.Book
	// Census holds the backend inventories the fleet is built from.
	Census *entities.Census
}

// processLookup returns each agent row's open process, read once on the first row that has one, so a
// fleet with no rows opens no store. Only an agent here has a process here; one on another host is
// placed by that host, and carries whether that host's link is down.
func processLookup(
	ctx context.Context,
	db *store.Store,
	views map[string]orchd.AgentView,
	linkedHosts func() (map[orchd.HostId]store.LinkedHost, error),
) func(agentID string) (*rowProcess, error) {
	var processes map[string]store.StoredProcess
	processesRead := false
	return func(agentID string) (*rowProcess, error) {
		if _, ok := views[agentID]; !ok {
			return nil, nil
		}
		linked, err := linkedHosts()
		if err != nil {
			return nil, err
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

// FleetStatus is the fleet as this orchd sees it, in orch's one status-row shape, for the caller. It
// reads the lease facts once, hands them to the build, logs what each phase of the build spent, and
// marks each row with whether a bridge is attached to its agent.
func FleetStatus(ctx context.Context, state *DaemonState, caller *string) (orchd.FleetStatus, error) {
	db := state.Store.Get()
	clock := NewPhaseClock(func() float64 { return float64(time.Now().UnixNano()) / float64(time.Millisecond) })
	fleet, err := db.AgentViewIndex(ctx)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	facts := agent.FleetLeaseFacts(ctx, db, fleet, linked)
	clock.Lap("leases")
	settings, err := GlobalSettings(ctx, state)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	built, err := BuildFleetStatus(ctx, state.Directory, db, settings, FleetStatusOptions{PackageRoot: state.PackageRoot(), Presence: state.Presence, Census: state.Census, LeaseFacts: &facts, Caller: caller, OnPhase: clock.Lap})
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	state.Services.Logger.Trace("status.phases", clock.LogFields()...)
	rows := make([]orchd.StatusRow, 0, len(built.Rows))
	for _, row := range built.Rows {
		attached := links.LinkAttached(row.Key)
		row.BridgeAttached = &attached
		rows = append(rows, row)
	}
	return orchd.FleetStatus{Names: built.Names, Rows: rows}, nil
}

// BuildFleetStatus is the fleet status: one row per agent, with the names every id a row points at
// resolves to.
func BuildFleetStatus(ctx context.Context, directory types.OrchDir, db *store.Store, settings types.OrchSettings, options FleetStatusOptions) (orchd.FleetStatus, error) {
	phase := func(name string) {
		if options.OnPhase != nil {
			options.OnPhase(name)
		}
	}
	var linked map[orchd.HostId]store.LinkedHost
	linkedRead := false
	linkedHosts := func() (map[orchd.HostId]store.LinkedHost, error) {
		if !linkedRead {
			read, err := db.LinkedHosts(ctx)
			if err != nil {
				return nil, err
			}
			linked = read
			linkedRead = true
		}
		return linked, nil
	}
	fleet, err := db.AgentViewIndex(ctx)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	views := store.LiveViews(fleet)
	var leaseFacts shared.LeaseFacts
	if options.LeaseFacts != nil {
		leaseFacts = *options.LeaseFacts
	} else {
		hosts, err := linkedHosts()
		if err != nil {
			return orchd.FleetStatus{}, err
		}
		leaseFacts = agent.FleetLeaseFacts(ctx, db, fleet, hosts)
	}
	processOf := processLookup(ctx, db, views, linkedHosts)
	phase("index")
	built, err := entities.BuildEntities(ctx, db, options.Presence, settings, options.Census)
	if err != nil {
		return orchd.FleetStatus{}, err
	}
	sorted := entities.SortEntities(built)
	phase("entities")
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
		row, err := statusRowFromEntity(ctx, db, options.PackageRoot, options.Presence, entity, views, leaseFacts, questionOf, processOf, askedByOf, options.Caller)
		if err != nil {
			return orchd.FleetStatus{}, err
		}
		rows = append(rows, row)
	}
	phase("rows")
	// Names come off the whole index: an ended spawner or holder is still named.
	names := FleetNames(rows, fleet, settings.Spaces)
	phase("names")
	return orchd.FleetStatus{Names: orchd.FleetNames{Agents: names.Agents, Spaces: names.Spaces}, Rows: rows}, nil
}
