package status

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fleetSnapshot is the fleet as one status run counts it.
type fleetSnapshot struct {
	orchd.FleetStatus
	AgentsSeen int
	Alive      int
	OtherLive  int
	// Roots are the live terminals and harness sessions, and whether the caller is one.
	Roots rootTally
	// BackendAnswered is whether a backend inventory actually contributed rows to this snapshot.
	BackendAnswered bool
}

// statusResult is what a status run reads.
type statusResult struct {
	fleetSnapshot
	// host is whether the table needs the HOST column: the fleet runs on more than one host.
	host bool
}

var emptyFleetNames = orchd.FleetNames{Agents: map[string]string{}, Spaces: map[string]string{}}

// normalizeStatusRow returns the row with the state a person reads.
func normalizeStatusRow(row statusRow) statusRow {
	row.State = agentstate.DisplayStatusState(row)
	return row
}

// rootCount counts the live roots of one kind, and whether the caller is one of them.
func rootCount(rows []statusRow, kind string, callerId orchd.Optional[string]) kindRootCount {
	live := 0
	yours := false
	for _, row := range rows {
		if !row.Kind.Set || string(row.Kind.Value) != kind || !row.Alive {
			continue
		}
		live++
		if callerId == orchd.Some(row.Key) {
			yours = true
		}
	}
	others := live
	if yours {
		others--
	}
	return kindRootCount{Yours: yours, Others: others}
}

// rowCountsResult is what a status run reports about rows.
type rowCountsResult struct {
	Alive           int
	OtherLive       int
	Roots           rootTally
	BackendAnswered bool
}

// rowCounts returns the counts a status run reports about rows, as `callerId` sees them.
func rowCounts(rows []statusRow, callerId orchd.Optional[string]) rowCountsResult {
	counts := rowCountsResult{
		Roots: rootTally{Terminals: rootCount(rows, "operator", callerId), Sessions: rootCount(rows, "session", callerId)},
	}
	for _, row := range rows {
		if row.Alive {
			counts.Alive++
		}
		// Another orch's agents: spawned agents someone else holds. A terminal or a harness session
		// is a root, nobody's agent, so it is never counted as another orch's.
		if row.Kind.Set && string(row.Kind.Value) == "agent" && row.Managed && row.Alive && !row.Owned {
			counts.OtherLive++
		}
		if row.Backend.Set {
			counts.BackendAnswered = true
		}
	}
	return counts
}

func snapshot(fleet fleetStatus, callerId orchd.Optional[string]) fleetSnapshot {
	normalized := make([]statusRow, len(fleet.Rows))
	for i, row := range fleet.Rows {
		normalized[i] = normalizeStatusRow(row)
	}
	counts := rowCounts(normalized, callerId)
	return fleetSnapshot{
		FleetStatus:     fleetStatus{Names: fleet.Names, Rows: normalized},
		AgentsSeen:      len(normalized),
		Alive:           counts.Alive,
		OtherLive:       counts.OtherLive,
		Roots:           counts.Roots,
		BackendAnswered: counts.BackendAnswered,
	}
}

func readFleet(ctx context.Context, out *output.Output, settings *types.OrchSettings, services types.DaemonClient, caller orchd.Optional[string]) (fleetSnapshot, error) {
	if settings == nil {
		return snapshot(fleetStatus{Names: emptyFleetNames, Rows: []statusRow{}}, caller), nil
	}
	fleet, err := commands.ReadRpc(ctx, out, services, wire.StatusCall(wire.StatusParams{Caller: caller}), nil)
	if err != nil {
		return fleetSnapshot{}, err
	}
	return snapshot(fleet, caller), nil
}

// resolveStatusAgent returns the row key `--agent` names, resolved once by orchd; nil when no agent was named.
func resolveStatusAgent(ctx context.Context, out *output.Output, services types.DaemonClient, options statusOptions) (orchd.Optional[string], error) {
	if !options.Agent.Set {
		return orchd.Optional[string]{}, nil
	}
	resolved, err := commands.ResolveEntity(ctx, out, services, options.Agent.Value, commands.ResolveOptions{All: options.All})
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(resolved.Entity.Key), nil
}

func localStatus(ctx context.Context, out *output.Output, settings *types.OrchSettings, services types.DaemonClient, scope fleetScope) (fleetSnapshot, error) {
	var callerId orchd.Optional[string]
	if scope.Caller != nil {
		callerId = scope.Caller.ID
	}
	fleet, err := readFleet(ctx, out, settings, services, callerId)
	if err != nil {
		return fleetSnapshot{}, err
	}
	fleet.Rows = scopeFleetRows(fleet.Rows, scope)
	return fleet, nil
}

// statusScope returns the rows `status` keeps, from its flags, its caller, and the key `--agent` resolved to.
func statusScope(options statusOptions, caller callerScope, agentKey orchd.Optional[string]) fleetScope {
	return fleetScope{
		All:      options.All,
		Only:     options.Only,
		Hide:     options.Hide.States,
		Caller:   &caller,
		AgentKey: agentKey,
		Space:    options.Space,
	}
}

// readStatusResult reads the fleet from orchd and keeps the rows the options and the caller allow.
func readStatusResult(ctx context.Context, out *output.Output, services types.DaemonClient, options statusOptions, caller callerScope, agentKey orchd.Optional[string]) (statusResult, error) {
	settings, err := services.Settings.CurrentOrNull()
	if err != nil {
		return statusResult{}, err
	}
	local, err := localStatus(ctx, out, settings, services, statusScope(options, caller, agentKey))
	if err != nil {
		return statusResult{}, err
	}
	return statusResult{fleetSnapshot: local, host: spansHosts(local.Rows)}, nil
}

// spansHosts says whether a fleet whose agents run on more than one host needs the HOST column to tell them apart.
func spansHosts(rows []statusRow) bool {
	hosts := map[orchd.HostId]struct{}{}
	for _, row := range rows {
		hosts[row.Host.Id] = struct{}{}
	}
	return len(hosts) > 1
}
