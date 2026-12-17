// Package admission rules on a spawn before it creates anything: the fleet's limits, the host's
// memory, the names, and the models.
package admission

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CallerSelf is who asked for the spawn, as orchd resolved its credential.
type CallerSelf = wire.SelfResult

// LiveFleet is the live fleet as the admission checks read it, from the store: live views by id,
// presence by id.
type LiveFleet struct {
	Views    map[string]orchd.AgentView
	Presence map[string]*orchd.PresenceEntry
}

// LiveFleetOf reads the live fleet from the store.
func LiveFleetOf(ctx context.Context, db *store.Store, book *presence.Book) (LiveFleet, error) {
	all, err := db.AgentViews(ctx)
	if err != nil {
		return LiveFleet{}, err
	}
	views := make(map[string]orchd.AgentView, len(all))
	for _, view := range all {
		if !view.EndedAt.Set {
			views[view.Id] = view
		}
	}
	entries, err := book.PresenceList(ctx)
	if err != nil {
		return LiveFleet{}, err
	}
	byID := shared.IndexPresenceByID(entries)
	pointers := make(map[string]*orchd.PresenceEntry, len(byID))
	for id, entry := range byID {
		entry := entry
		pointers[id] = &entry
	}
	return LiveFleet{Views: views, Presence: pointers}, nil
}

// spawnPolicyOffers adds the role noun's one map spelling to a refusal; renaming the term renames this message with it.
func spawnPolicyOffers(message string) string {
	return message + " bind the task to a live " + policy.Term("slave") + " (orch dispatch <name>) or put it on the pack queue (orch queue add)"
}

// capacitySettings is the part of the settings the capacity policy reads.
func capacitySettings(settings types.OrchSettings) policy.CapacitySettings {
	var result policy.CapacitySettings
	result.Fleet.MaxAgentsPerPack = float64(settings.Fleet.MaxAgentsPerPack)
	result.Fleet.MaxAgentsPerSpace = map[string]float64{}
	for space, cap := range settings.Fleet.MaxAgentsPerSpace {
		result.Fleet.MaxAgentsPerSpace[space] = float64(cap)
	}
	if settings.Fleet.MaxAgentsTotal.Set {
		total := float64(settings.Fleet.MaxAgentsTotal.Value)
		result.Fleet.MaxAgentsTotal = orchd.Some(total)
	}
	result.Spaces = settings.Spaces
	return result
}

// livePackMembers counts the live members of the spawner's pack, the spawner itself included. A
// bare operator session has no pack: its scope is the space it spawns into, and with no space
// named it fills nothing but the fleet it asks for.
func livePackMembers(thisHost hosts.Here, settings types.OrchSettings, space orchd.Optional[string], views map[string]orchd.AgentView, presenceByID map[string]*orchd.PresenceEntry, packRoot orchd.Optional[string]) (float64, error) {
	if !packRoot.Set && !space.Set {
		return 1, nil
	}
	host, err := thisHost.Identity()
	if err != nil {
		return 0, err
	}
	scope := policy.CapacityScope{}
	if packRoot.Set {
		scope.PackRootID = policy.OptionalString{Present: true, Value: packRoot}
	} else {
		scope.PackSpace = policy.OptionalString{Present: true, Value: space}
	}
	capacity := policy.ComputeFleetCapacity(views, presenceByID, capacitySettings(settings), host, scope)
	// The root itself counts as a live member when it holds no row of its own.
	rootWithoutRow := 0.0
	if !packRoot.Set {
		rootWithoutRow = 1
	} else if _, ok := views[packRoot.Value]; !ok {
		rootWithoutRow = 1
	}
	var used float64
	for _, pack := range capacity.Packs {
		used += pack.Used
	}
	return used + rootWithoutRow, nil
}

// spawnPolicyError returns a spawn policy refusal without allocating a handle, worktree, or queue entry.
// It is absent when the spawn fits.
func spawnPolicyError(thisHost hosts.Here, settings types.OrchSettings, space orchd.Optional[string], requested int64, views map[string]orchd.AgentView, presenceByID map[string]*orchd.PresenceEntry, spawnerID orchd.Optional[string]) (orchd.Optional[string], error) {
	// Depth is read off the ONE provenance walk (`policy/provenance.go`); the pack root is the fact
	// the store already holds (`agents.root_agent_id`), so nothing here re-derives what a row
	// states. A spawner with no row of its own (a self-registered orch) is its own root at depth 0.
	lookup := policy.ProvenanceOf(views)
	depth := 0
	if spawnerID.Set {
		depth = policy.DepthOf(lookup, spawnerID.Value)
	}
	maxDepth := settings.Fleet.MaxDepth
	if int64(depth) >= maxDepth {
		message := spawnPolicyOffers(fmt.Sprintf("maximum spawn depth is %d (this spawner is at depth %d; fleet.max_depth).", maxDepth, depth)) + " Raise it with `orch settings`."
		return orchd.Some(message), nil
	}
	var packRoot orchd.Optional[string]
	if spawnerID.Set {
		root := spawnerID.Value
		if view, ok := views[spawnerID.Value]; ok && view.RootAgentId != "" {
			root = view.RootAgentId
		}
		packRoot = orchd.Some(root)
	}
	live, err := livePackMembers(thisHost, settings, space, views, presenceByID, packRoot)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	limit := settings.Fleet.MaxAgentsPerPack
	if live+float64(requested) > float64(limit) {
		message := spawnPolicyOffers(fmt.Sprintf("pack cap %d exceeded (%s + %d requested; fleet.max_agents_per_pack).", limit, util.CountOf(live, "live member"), requested))
		return orchd.Some(message), nil
	}
	return orchd.Optional[string]{}, nil
}

// AssertSpawnPolicy refuses a spawn the policy refuses.
func AssertSpawnPolicy(thisHost hosts.Here, settings types.OrchSettings, space orchd.Optional[string], requested int64, views map[string]orchd.AgentView, presenceByID map[string]*orchd.PresenceEntry, spawnerID orchd.Optional[string]) error {
	refused, err := spawnPolicyError(thisHost, settings, space, requested, views, presenceByID, spawnerID)
	if err != nil {
		return err
	}
	if refused.Set && refused.Value != "" {
		return refusal.NewSpawnRefusalError("spawn refused: " + refused.Value)
	}
	return nil
}

// AssertTabCapacity refuses a spawn or tile that would crowd one tab past `fleet.max_agents_per_tab`.
// occupied is what the tab holds now: a new tab holds nothing, an existing one is counted through
// the environment's layout capability, never a plexer call.
func AssertTabCapacity(settings types.OrchSettings, tab string, occupied, requested int64) error {
	limit := settings.Fleet.MaxAgentsPerTab
	if occupied+requested <= limit {
		return nil
	}
	return refusal.NewSpawnRefusalError(fmt.Sprintf("spawn refused: would put tab %s at %d/%d agents (%d placed + %d requested; fleet.max_agents_per_tab). Open another tab: orch spawn <name>... --tab <tab>.", tab, occupied+requested, limit, occupied, requested))
}

// AssertSpaceCapacity refuses a spawn that would put its space past `fleet.max_agents_per_space`.
// A space spans hosts, so the orchd that was asked rules on it wherever the agents will run.
func AssertSpaceCapacity(settings types.OrchSettings, space orchd.Optional[string], requested int64, views map[string]orchd.AgentView, presenceByID map[string]*orchd.PresenceEntry) error {
	if !space.Set {
		return nil
	}
	spaceLive := policy.LiveSpawnCounts(views, presenceByID)[space.Value]
	spaceCap, ok := settings.Fleet.MaxAgentsPerSpace[space.Value]
	if ok && spaceLive+float64(requested) > float64(spaceCap) {
		return refusal.NewSpawnRefusalError(fmt.Sprintf("spawn refused: would put %s at %g/%d agents (%g live + %d requested; fleet.max_agents_per_space.%s)", space.Value, spaceLive+float64(requested), spaceCap, spaceLive, requested, space.Value))
	}
	return nil
}

// assertHostCapacity refuses a spawn that would put this host past `fleet.max_agents_total`. The
// limit is this host's own: it counts the agents that run here, and only this host's orchd rules on it.
func assertHostCapacity(thisHost hosts.Here, settings types.OrchSettings, requested int64, views map[string]orchd.AgentView, presenceByID map[string]*orchd.PresenceEntry) error {
	host, err := thisHost.Identity()
	if err != nil {
		return err
	}
	total := policy.ComputeFleetCapacity(views, presenceByID, capacitySettings(settings), host, policy.CapacityScope{}).Total
	if total.Cap.Set && total.Used+float64(requested) > total.Cap.Value {
		return refusal.NewSpawnRefusalError(fmt.Sprintf("spawn refused: would put host %s at %g/%g agents (%g live + %d requested; fleet.max_agents_total)", total.Host, total.Used+float64(requested), total.Cap.Value, total.Used, requested))
	}
	return nil
}

// assertHostMemory refuses a spawn while this host is under `fleet.min_free_memory_mb`. The memory
// is this host's, so the refusal names it: the asker may be another host's orchd.
func assertHostMemory(thisHost hosts.Here, settings types.OrchSettings) error {
	lowMemory := policy.MemoryRefusal(settings, policy.AvailableMemoryMb())
	if lowMemory != nil && *lowMemory != "" {
		host, err := thisHost.Identity()
		if err != nil {
			return err
		}
		return refusal.NewSpawnRefusalError(fmt.Sprintf("spawn refused on host %s: %s", host.Name, *lowMemory))
	}
	return nil
}

// AssertSpawnCapacity rules on the space cap and this host's total, for agents that will run here.
func AssertSpawnCapacity(thisHost hosts.Here, settings types.OrchSettings, space orchd.Optional[string], requested int64, views map[string]orchd.AgentView, presenceByID map[string]*orchd.PresenceEntry) error {
	if err := AssertSpaceCapacity(settings, space, requested, views, presenceByID); err != nil {
		return err
	}
	return assertHostCapacity(thisHost, settings, requested, views, presenceByID)
}

// AssertHostAdmits rules on this host's own limits, for agents another host's orchd asked it to
// run: its memory floor and its agent total. The asking orchd ruled on depth, pack and space; it
// cannot rule on these, because they are this host's settings and this host's agents.
func AssertHostAdmits(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, settings types.OrchSettings, requested int64) error {
	if err := assertHostMemory(thisHost, settings); err != nil {
		return err
	}
	fleet, err := LiveFleetOf(ctx, db, book)
	if err != nil {
		return err
	}
	return assertHostCapacity(thisHost, settings, requested, fleet.Views, fleet.Presence)
}

// newSpaceAction is exactly what opening a space for this fleet would do. Every field the human
// must see is here: it is both what they read and what the grant is bound to, so the two can never
// describe different actions.
func newSpaceAction(settings types.SpawnSettings, backend types.Backend[types.BackendHandle]) types.GrantAction {
	return types.GrantAction{
		Kind: "spawn.new-space",
		Params: map[string]string{
			"plexer": string(backend.ID()),
			"cwd":    settings.Cwd,
			"agents": fmt.Sprint(len(settings.Agents)),
			"name":   settings.Prefix,
		},
	}
}

// AssertNewSpaceGranted refuses a caller with no space of its own that takes one unasked, because
// opening a space puts a window on the human's screen. There is no flag to pass here: a flag is
// typed by whoever runs the command, which is the agent.
func AssertNewSpaceGranted(ctx context.Context, actor orchd.Optional[string], settings types.SpawnSettings, backend types.Backend[types.BackendHandle], guard types.Guard) (types.GrantAction, error) {
	action := newSpaceAction(settings, backend)
	admitted, err := guard.Gate(ctx, action, actor)
	if err != nil {
		return types.GrantAction{}, err
	}
	if admitted.Granted {
		return action, nil
	}
	id := string(backend.ID())
	return types.GrantAction{}, refusal.NewSpawnRefusalError("orch is not running inside a " + id + " space, so this spawn would open a NEW " + id + " space.\n" +
		"Ask the user to approve it in another terminal:\n\n    orch grant " + string(admitted.RequestID) + "\n\n" +
		"then retry this exact command. Or pass --space <space> to place the fleet in an open space," +
		" or drop --plexer and pass --prompt to launch headless with no space at all.")
}

// AdmitSpawnModels admits each local agent's model before the plan: a short name comes back
// expanded, so the plan's preview and every launch run the spec the harness receives. A linked
// host admits its own agents' models.
func AdmitSpawnModels(params wire.SpawnParams, settingsFile types.OrchSettings, catalogue types.ModelCatalogue, packageRoot string, book *presence.Book) (wire.SpawnParams, error) {
	if params.Host.Set {
		return params, nil
	}
	admitted := params
	admitted.Agents = make([]orchd.SpawnAgent, len(params.Agents))
	for i, agent := range params.Agents {
		model, err := AdmitLaunchModel(settingsFile, types.AdapterId(agent.Harness), catalogue, agent.Model, packageRoot, book)
		if err != nil {
			return wire.SpawnParams{}, err
		}
		agent.Model = model
		admitted.Agents[i] = agent
	}
	return admitted, nil
}

// AdmitSpawn refuses a planned spawn before it creates anything: the host's memory and the name
// prefix. A refused spawn leaves no handle, no worktree and no queue entry. Depth and pack size
// refused before the plan (AssertSpawnPolicy).
func AdmitSpawn(thisHost hosts.Here, settings types.SpawnSettings) error {
	// Memory is the limit of the host the agents run on; a linked host's orchd checks its own.
	if settings.Host == nil {
		if err := assertHostMemory(thisHost, types.OrchSettings{Fleet: settings.Fleet}); err != nil {
			return err
		}
	}
	// A plexer may reject an invalid prefix, so no placement side effect may precede it.
	if err := policy.AssertValidAgentName(settings.Prefix); err != nil {
		return refusal.NewSpawnRefusalError(err.Error())
	}
	return nil
}

// ClaimSpawnNames asserts every already-resolved name is free in this space, before anything is
// created. Separate from resolution because freeness reads live state.
func ClaimSpawnNames(views map[string]orchd.AgentView, presenceByID map[string]*orchd.PresenceEntry, names []string, space orchd.Optional[string]) ([]string, error) {
	for _, name := range names {
		if err := policy.AssertNameFree(views, presenceByID, name, space); err != nil {
			return nil, refusal.NewSpawnRefusalError(err.Error())
		}
	}
	return append([]string{}, names...), nil
}
