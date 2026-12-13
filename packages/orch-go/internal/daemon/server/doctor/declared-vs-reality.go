package doctor

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DeclaredVsRealityDependencies provides the real-world reads a comparison checks against.
type DeclaredVsRealityDependencies = types.DeclaredVsRealityDependencies

// defaultDependencies reads the real world through the store and the registered backends.
func defaultDependencies(ctx context.Context, db *store.Store) types.DeclaredVsRealityDependencies {
	return types.DeclaredVsRealityDependencies{
		ProcessAlive:    func(_ types.OrchDir, process orchd.HostedProcess) bool { return defaultProcessAlive(ctx, db, process) },
		PlexerInventory: func(plexerID string) []types.PlexerInventoryEntry { return defaultInventory(ctx, plexerID) },
		AgentStatus: func(_ types.OrchDir, agentID string) *orchd.AgentStatusRow {
			status, err := db.SelectAgentStatus(ctx, agentID)
			if err != nil {
				return nil
			}
			return status
		},
	}
}

// defaultProcessAlive is whether a recorded process is anything but dead: a process orch cannot place or
// ask about is unknown, which is never dead.
func defaultProcessAlive(ctx context.Context, db *store.Store, process orchd.HostedProcess) bool {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return true
	}
	liveness, err := processplace.ProcessLiveness(process, linked)
	if err != nil {
		return true
	}
	return liveness != orchd.LivenessDead
}

func defaultInventory(ctx context.Context, plexerID string) []types.PlexerInventoryEntry {
	backend, found := registry.GetBackend(plexerID)
	if !found {
		return []types.PlexerInventoryEntry{}
	}
	rows, has, err := backend.Inventory(ctx)
	if !has || err != nil {
		return []types.PlexerInventoryEntry{}
	}
	entries := make([]types.PlexerInventoryEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, types.PlexerInventoryEntry{Handle: row.Handle})
	}
	return entries
}

// RecordedProcessAlive asks through injected processAlive so a check can be run against a stated
// reality, which is the whole point of comparing declared to real.
func RecordedProcessAlive(ctx context.Context, orchDir types.OrchDir, db *store.Store, agentID string, dependencies types.DeclaredVsRealityDependencies) (bool, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	place, err := processplace.PlaceAgentIfAny(ctx, db, agentID, linked)
	if err != nil {
		return false, err
	}
	if place == nil {
		return false, nil
	}
	switch located := place.(type) {
	case types.HereAgentPlace:
		process, err := db.CurrentProcess(ctx, located.Agent)
		if err != nil || process == nil {
			return false, err
		}
		return dependencies.ProcessAlive(orchDir, process.HostedProcess), nil
	case types.LinkedAgentPlace, types.UnreachableAgentPlace:
		// Another host's orchd answers for its own agents' processes; from here that is unknown,
		// which is never dead.
		return true, nil
	default:
		return false, nil
	}
}

func leaseFindings(ctx context.Context, orchDir types.OrchDir, db *store.Store, dependencies types.DeclaredVsRealityDependencies) ([]string, error) {
	rows, err := db.OpenLeaseRows(ctx)
	if err != nil {
		return nil, err
	}
	findings := make([]string, 0)
	for _, row := range rows {
		alive, err := RecordedProcessAlive(ctx, orchDir, db, row.HolderID, dependencies)
		if err != nil {
			return nil, err
		}
		if !alive {
			findings = append(findings, "lease row agent="+row.AgentID+" holder="+row.HolderID+": recorded holder process is not alive; real process is absent or dead. Fix: release or adopt the lease deliberately, then renew it with a live holder")
		}
	}
	return findings, nil
}

func environmentFindings(ctx context.Context, db *store.Store, dependencies types.DeclaredVsRealityDependencies) ([]string, error) {
	rows, err := db.OpenEnvironmentRows(ctx)
	if err != nil {
		return nil, err
	}
	findings := make([]string, 0)
	for _, row := range rows {
		reality := dependencies.PlexerInventory(row.PlexerID)
		if reality == nil {
			continue
		}
		found := false
		for _, entry := range reality {
			if fmt.Sprint(entry.Handle) == row.Handle {
				found = true
				break
			}
		}
		if !found {
			findings = append(findings, "environment row agent="+row.AgentID+": recorded plexer="+row.PlexerID+" handle="+row.Handle+", but the real plexer has no such handle. Fix: inspect the plexer and record the agent's current environment or close the ended agent")
		}
	}
	return findings, nil
}

func orphanFindings(ctx context.Context, orchDir types.OrchDir, db *store.Store, dependencies types.DeclaredVsRealityDependencies) ([]string, error) {
	rows, err := db.OpenOrphanRows(ctx)
	if err != nil {
		return nil, err
	}
	findings := make([]string, 0)
	for _, row := range rows {
		if row.SpawnerID == nil {
			continue
		}
		agentAlive, err := RecordedProcessAlive(ctx, orchDir, db, row.AgentID, dependencies)
		if err != nil {
			return nil, err
		}
		if !agentAlive {
			continue
		}
		spawnerAlive, err := RecordedProcessAlive(ctx, orchDir, db, *row.SpawnerID, dependencies)
		if err != nil {
			return nil, err
		}
		if !spawnerAlive {
			findings = append(findings, "orphan row agent="+row.AgentID+" spawner="+*row.SpawnerID+": recorded agent is live with no lease, but the real spawner process is not alive. Fix: adopt the agent deliberately or close it; do not wait for an automatic reap")
		}
	}
	return findings, nil
}

func tuningFindings(ctx context.Context, orchDir types.OrchDir, db *store.Store, dependencies types.DeclaredVsRealityDependencies) ([]string, error) {
	views, err := db.LiveAgentViews(ctx)
	if err != nil {
		return nil, err
	}
	findings := make([]string, 0)
	for _, agent := range views {
		tuning, err := db.CurrentTuning(ctx, agent.Id)
		if err != nil {
			return nil, err
		}
		status := dependencies.AgentStatus(orchDir, agent.Id)
		if tuning == nil || status == nil {
			continue
		}
		declared := policy.ModelSpec(tuning.Model, tuning.Thinking)
		runningModel := nullableText(status.ModelProvider) + "/" + nullableText(status.ModelId)
		running := policy.ModelSpec(runningModel, status.Thinking)
		if declared != running {
			findings = append(findings, "agent "+agent.Name+": declared "+declared+", running "+running)
		}
	}
	return findings, nil
}

// nullableText spells an absent value as a template literal spells null.
func nullableText(value *string) string {
	if value == nil {
		return "null"
	}
	return *value
}

// CheckDeclaredVsReality compares recorded state with the process, plexer, and harness facts that
// can be observed now.
func CheckDeclaredVsReality(ctx context.Context, orchDir types.OrchDir, db *store.Store, dependencies *types.DeclaredVsRealityDependencies) (types.CheckResult, error) {
	if _, err := os.Stat(store.DatabasePath(orchDir)); os.IsNotExist(err) {
		return types.CheckResult{ID: "declared-vs-reality", Label: "Declared vs reality", Status: types.CheckStatusOk, Detail: "no store to compare"}, nil
	} else if err != nil {
		return types.CheckResult{}, err
	}
	selected := defaultDependencies(ctx, db)
	if dependencies != nil {
		selected = *dependencies
	}
	lease, err := leaseFindings(ctx, orchDir, db, selected)
	if err != nil {
		return types.CheckResult{}, err
	}
	environment, err := environmentFindings(ctx, db, selected)
	if err != nil {
		return types.CheckResult{}, err
	}
	orphan, err := orphanFindings(ctx, orchDir, db, selected)
	if err != nil {
		return types.CheckResult{}, err
	}
	tuning, err := tuningFindings(ctx, orchDir, db, selected)
	if err != nil {
		return types.CheckResult{}, err
	}
	findings := append(lease, environment...)
	findings = append(findings, orphan...)
	findings = append(findings, tuning...)
	if len(findings) == 0 {
		return types.CheckResult{ID: "declared-vs-reality", Label: "Declared vs reality", Status: types.CheckStatusOk, Detail: "no declared-vs-reality mismatches"}, nil
	}
	return types.CheckResult{ID: "declared-vs-reality", Label: "Declared vs reality", Status: types.CheckStatusWarn, Detail: "" + strings.Join(findings, "\n    ")}, nil
}
