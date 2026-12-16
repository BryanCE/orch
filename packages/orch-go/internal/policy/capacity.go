package policy

import (
	"encoding/json"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// The capacity shapes are the protocol's own: orchd answers a capacity read with them unchanged.
type CapacityRoot = orchd.CapacityRoot
type CapacityPack = orchd.CapacityPack
type CapacitySpace = orchd.CapacitySpace
type CapacityTotal = orchd.CapacityTotal
type FleetCapacity = orchd.FleetCapacity

// HeldCapacity includes each pack's live members by space.
type HeldCapacity struct {
	Packs          []CapacityPack                `json:"packs"`
	Spaces         []CapacitySpace               `json:"spaces"`
	Total          CapacityTotal                 `json:"total"`
	MembersBySpace map[string]map[string]float64 `json:"membersBySpace"`
}

// CapacitySettings contains fleet limits and optional display names for spaces.
type CapacitySettings struct {
	Fleet struct {
		MaxAgentsPerPack  float64                 `json:"max_agents_per_pack"`
		MaxAgentsPerSpace map[string]float64      `json:"max_agents_per_space"`
		MaxAgentsTotal    orchd.Optional[float64] `json:"max_agents_total"`
	} `json:"fleet"`
	Spaces map[string]string `json:"spaces"`
}

// CapacityScope selects a pack root or the roots with members in one space.
type CapacityScope struct {
	PackRootID OptionalString `json:"packRootId,omitempty"`
	PackSpace  OptionalString `json:"packSpace,omitempty"`
}

// OptionalString preserves the difference between an absent field and an explicit null.
type OptionalString struct {
	Present bool
	Value   orchd.Optional[string]
}

// UnmarshalJSON decodes a string field while retaining explicit null.
func (value *OptionalString) UnmarshalJSON(data []byte) error {
	value.Present = true
	if string(data) == "null" {
		value.Value = orchd.Optional[string]{}
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	value.Value = orchd.Some(text)
	return nil
}

// packsUsed returns the live members across every pack.
func packsUsed(capacity orchd.FleetCapacity) float64 {
	var used float64
	if capacity.Packs != nil {
		for _, pack := range capacity.Packs {
			used += pack.Used
		}
	}
	return used
}

func presenceAliveViews(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry) []orchd.AgentView {
	live := make([]orchd.AgentView, 0, len(views))
	for _, view := range views {
		if !view.EndedAt.Set && types.NotDead(presence[view.Id]) {
			live = append(live, view)
		}
	}
	return live
}

// LiveSpawnCounts counts live agents by their non-null orch space.
func LiveSpawnCounts(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry) map[string]float64 {
	counts := make(map[string]float64)
	for _, view := range presenceAliveViews(views, presence) {
		if view.Environment.Space.Set {
			counts[view.Environment.Space.Value]++
		}
	}
	return counts
}

func rootAgent(view orchd.AgentView, views map[string]orchd.AgentView) CapacityRoot {
	if declared, ok := views[view.RootAgentId]; ok {
		return CapacityRoot{Id: declared.Id, Name: declared.Name}
	}
	seen := map[string]bool{view.Id: true}
	current := view
	for current.SpawnedBy.Set && !seen[current.SpawnedBy.Value] {
		seen[current.SpawnedBy.Value] = true
		parent, ok := views[current.SpawnedBy.Value]
		if !ok {
			break
		}
		current = parent
	}
	name := current.Name
	if current.Id == view.Id {
		name = view.Name
	}
	return CapacityRoot{Id: view.RootAgentId, Name: name}
}

// FleetCapacity computes every pack and space plus the given host's own total.
func FleetCapacityOf(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry, settings CapacitySettings, host orchd.HostIdentity) HeldCapacity {
	live := presenceAliveViews(views, presence)
	packsByRoot := make(map[string]CapacityPack)
	members := make(map[string]map[string]float64)
	for _, view := range live {
		root := rootAgent(view, views)
		pack := packsByRoot[root.Id]
		pack.Root, pack.Cap, pack.Used = root, settings.Fleet.MaxAgentsPerPack, pack.Used+1
		packsByRoot[root.Id] = pack
		bySpace := members[root.Id]
		if bySpace == nil {
			bySpace = make(map[string]float64)
			members[root.Id] = bySpace
		}
		key := "null"
		if view.Environment.Space.Set {
			key = view.Environment.Space.Value
		}
		bySpace[key]++
	}
	packs := make([]CapacityPack, 0, len(packsByRoot))
	for _, pack := range packsByRoot {
		packs = append(packs, pack)
	}
	sort.Slice(packs, func(i, j int) bool { return packs[i].Root.Id < packs[j].Root.Id })
	counts := LiveSpawnCounts(views, presence)
	spaceIDs := slices.Sorted(maps.Keys(counts))
	spaces := make([]CapacitySpace, 0, len(spaceIDs))
	for _, id := range spaceIDs {
		name := shared.SpaceName(orchd.Some(id), settings.Spaces)
		cap := settings.Fleet.MaxAgentsPerSpace[id]
		capPtr := orchd.Some(cap)
		if _, ok := settings.Fleet.MaxAgentsPerSpace[id]; !ok {
			capPtr = orchd.Optional[float64]{}
		}
		spaces = append(spaces, CapacitySpace{Name: name.Value, Used: counts[id], Cap: capPtr})
	}
	var onHost float64
	for _, view := range live {
		if view.Environment.Host.Id == host.Id {
			onHost++
		}
	}
	return HeldCapacity{Packs: packs, Spaces: spaces, Total: CapacityTotal{Host: host.Name, Used: onHost, Cap: settings.Fleet.MaxAgentsTotal}, MembersBySpace: members}
}

// ScopeCapacity applies a root or space filter to packs, retaining fleet-wide spaces and total.
func ScopeCapacity(held HeldCapacity, scope CapacityScope) FleetCapacity {
	packs := held.Packs
	if scope.PackRootID.Present && scope.PackRootID.Value.Set {
		packs = make([]CapacityPack, 0, 1)
		for _, pack := range held.Packs {
			if pack.Root.Id == scope.PackRootID.Value.Value {
				packs = append(packs, pack)
			}
		}
	} else if scope.PackSpace.Present {
		packs = make([]CapacityPack, 0, len(held.Packs))
		for _, pack := range held.Packs {
			key := "null"
			if scope.PackSpace.Value.Set {
				key = scope.PackSpace.Value.Value
			}
			if used := held.MembersBySpace[pack.Root.Id][key]; used != 0 {
				pack.Used = used
				packs = append(packs, pack)
			}
		}
	}
	return FleetCapacity{Packs: packs, Spaces: held.Spaces, Total: held.Total}
}

// ComputeFleetCapacity computes fleet usage and applies the optional pack scope.
func ComputeFleetCapacity(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry, settings CapacitySettings, host orchd.HostIdentity, scope CapacityScope) FleetCapacity {
	return ScopeCapacity(FleetCapacityOf(views, presence, settings, host), scope)
}

// FormatCapacityLine renders the compact capacity summary used by command output.
func FormatCapacityLine(capacity FleetCapacity, selfID orchd.Optional[string]) string {
	packs := make([]CapacityPack, 0, len(capacity.Packs))
	for _, pack := range capacity.Packs {
		if selfID == orchd.Some(pack.Root.Id) || pack.Used > 1 {
			packs = append(packs, pack)
		}
	}
	sort.Slice(packs, func(i, j int) bool {
		aSelf := selfID == orchd.Some(packs[i].Root.Id)
		bSelf := selfID == orchd.Some(packs[j].Root.Id)
		if aSelf != bSelf {
			return aSelf
		}
		return packs[i].Root.Id < packs[j].Root.Id
	})
	lines := make([]string, 0, len(packs)+len(capacity.Spaces)+1)
	for _, pack := range packs {
		name := pack.Root.Name
		if selfID == orchd.Some(pack.Root.Id) {
			name = "you"
		}
		lines = append(lines, formatCapacityNumber("pack "+name, pack.Used, orchd.Some(pack.Cap)))
	}
	for _, entry := range capacity.Spaces {
		lines = append(lines, formatCapacityNumber("space "+entry.Name, entry.Used, entry.Cap))
	}
	lines = append(lines, formatCapacityNumber("host "+capacity.Total.Host, capacity.Total.Used, capacity.Total.Cap))
	return joinCapacity(lines)
}

func formatCapacityNumber(label string, used float64, cap orchd.Optional[float64]) string {
	capText := "unlimited"
	if cap.Set {
		capText = js.Number(cap.Value)
	}
	return label + " " + js.Number(used) + "/" + capText
}

func joinCapacity(lines []string) string {
	return strings.Join(lines, " - ")
}
