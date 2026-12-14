package status

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// FleetSnapshot is the fleet as one status run counts it.
type FleetSnapshot struct {
	FleetStatus
	AgentsSeen int
	Alive      int
	OtherLive  int
	// Roots are the live terminals and harness sessions, and whether the caller is one.
	Roots RootTally
	// BackendAnswered is whether a backend inventory actually contributed rows to this snapshot.
	BackendAnswered bool
}

// StatusResult is what a status run reads.
type StatusResult struct {
	FleetSnapshot
	// Host is whether the table needs the HOST column: the fleet runs on more than one host.
	Host bool
}

func noNames() FleetNames {
	return orchd.FleetNames{Agents: map[string]string{}, Spaces: map[string]string{}}
}

// NormalizeStatusRow returns the row with the state a person reads.
func NormalizeStatusRow(row StatusRow) StatusRow {
	row.State = agentstate.DisplayStatusState(row)
	return row
}

// rootCount counts the live roots of one kind, and whether the caller is one of them.
func rootCount(rows []StatusRow, kind string, callerId *string) RootCount {
	live := 0
	yours := false
	for _, row := range rows {
		if row.Kind == nil || string(*row.Kind) != kind || !row.Alive {
			continue
		}
		live++
		if callerId != nil && row.Key == *callerId {
			yours = true
		}
	}
	others := live
	if yours {
		others--
	}
	return RootCount{Yours: yours, Others: others}
}

// RowCountsResult is what a status run reports about rows.
type RowCountsResult struct {
	Alive           int
	OtherLive       int
	Roots           RootTally
	BackendAnswered bool
}

// RowCounts returns the counts a status run reports about rows, as `callerId` sees them.
func RowCounts(rows []StatusRow, callerId *string) RowCountsResult {
	counts := RowCountsResult{
		Roots: RootTally{Terminals: rootCount(rows, "operator", callerId), Sessions: rootCount(rows, "session", callerId)},
	}
	for _, row := range rows {
		if row.Alive {
			counts.Alive++
		}
		// Another orch's agents: spawned agents someone else holds. A terminal or a harness session
		// is a root, nobody's agent, so it is never counted as another orch's.
		if row.Kind != nil && string(*row.Kind) == "agent" && row.Managed && row.Alive && !row.Owned {
			counts.OtherLive++
		}
		if row.Backend != nil {
			counts.BackendAnswered = true
		}
	}
	return counts
}

func snapshot(fleet FleetStatus, callerId *string) FleetSnapshot {
	normalized := make([]StatusRow, len(fleet.Rows))
	for i, row := range fleet.Rows {
		normalized[i] = NormalizeStatusRow(row)
	}
	counts := RowCounts(normalized, callerId)
	return FleetSnapshot{
		FleetStatus:     FleetStatus{Names: fleet.Names, Rows: normalized},
		AgentsSeen:      len(normalized),
		Alive:           counts.Alive,
		OtherLive:       counts.OtherLive,
		Roots:           counts.Roots,
		BackendAnswered: counts.BackendAnswered,
	}
}

func readFleet(ctx context.Context, settings *types.OrchSettings, services types.DaemonClient, caller *string) (FleetSnapshot, error) {
	if settings == nil {
		return snapshot(FleetStatus{Names: noNames(), Rows: []StatusRow{}}, caller), nil
	}
	fleet, err := commands.ReadRpc[wire.StatusResult](ctx, services, "status", wire.StatusParams{Caller: caller}, nil)
	if err != nil {
		return FleetSnapshot{}, err
	}
	return snapshot(fleet, caller), nil
}

// ResolveStatusAgent returns the row key `--agent` names, resolved once by orchd; nil when no agent was named.
func ResolveStatusAgent(ctx context.Context, services types.DaemonClient, options StatusOptions) (*string, error) {
	if options.Agent == nil {
		return nil, nil
	}
	resolved, err := commands.ResolveEntity(ctx, services, *options.Agent, commands.ResolveOptions{All: options.All})
	if err != nil {
		return nil, err
	}
	key := resolved.Entity.Key
	return &key, nil
}

func localStatus(ctx context.Context, settings *types.OrchSettings, services types.DaemonClient, scope FleetScope) (FleetSnapshot, error) {
	var callerId *string
	if scope.Caller != nil {
		callerId = scope.Caller.ID
	}
	fleet, err := readFleet(ctx, settings, services, callerId)
	if err != nil {
		return FleetSnapshot{}, err
	}
	fleet.Rows = ScopeFleetRows(fleet.Rows, scope)
	return fleet, nil
}

// statusScope returns the rows `status` keeps, from its flags, its caller, and the key `--agent` resolved to.
func statusScope(options StatusOptions, caller CallerScope, agentKey *string) FleetScope {
	return FleetScope{
		All:      options.All,
		Only:     options.Only,
		Hide:     options.Hide.States,
		Caller:   &caller,
		AgentKey: agentKey,
		Space:    options.Space,
	}
}

// ReadStatusResult reads the fleet from orchd and keeps the rows the options and the caller allow.
func ReadStatusResult(ctx context.Context, services types.DaemonClient, options StatusOptions, caller CallerScope, agentKey *string) (StatusResult, error) {
	settings, err := services.Settings.CurrentOrNull()
	if err != nil {
		return StatusResult{}, err
	}
	local, err := localStatus(ctx, settings, services, statusScope(options, caller, agentKey))
	if err != nil {
		return StatusResult{}, err
	}
	return StatusResult{FleetSnapshot: local, Host: spansHosts(local.Rows)}, nil
}

// spansHosts says whether a fleet whose agents run on more than one host needs the HOST column to tell them apart.
func spansHosts(rows []StatusRow) bool {
	hosts := map[string]struct{}{}
	for _, row := range rows {
		hosts[row.Host.Id] = struct{}{}
	}
	return len(hosts) > 1
}
