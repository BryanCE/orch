package policy

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CapacityRoot identifies the root agent of a capacity pack.
type CapacityRoot struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CapacityPack is one pack measured against its per-pack cap.
type CapacityPack struct {
	Root CapacityRoot `json:"root"`
	Used float64      `json:"used"`
	Cap  float64      `json:"cap"`
}

// CapacitySpace is one space's live count and optional cap.
type CapacitySpace struct {
	Name string   `json:"name"`
	Used float64  `json:"used"`
	Cap  *float64 `json:"cap"`
}

// FleetCapacity contains capacity across packs, spaces and one host.
type FleetCapacity struct {
	Packs  []CapacityPack  `json:"packs"`
	Spaces []CapacitySpace `json:"spaces"`
	Total  CapacityTotal   `json:"total"`
}

// CapacityTotal is one host's live count and optional cap.
type CapacityTotal struct {
	Host string   `json:"host"`
	Used float64  `json:"used"`
	Cap  *float64 `json:"cap"`
}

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
		MaxAgentsPerPack  float64            `json:"max_agents_per_pack"`
		MaxAgentsPerSpace map[string]float64 `json:"max_agents_per_space"`
		MaxAgentsTotal    *float64           `json:"max_agents_total"`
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
	Value   *string
}

// UnmarshalJSON decodes a string field while retaining explicit null.
func (value *OptionalString) UnmarshalJSON(data []byte) error {
	value.Present = true
	if string(data) == "null" {
		value.Value = nil
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	value.Value = &text
	return nil
}

// PacksUsed returns the live members across every pack.
func PacksUsed(capacity orchd.FleetCapacity) float64 {
	var used float64
	if capacity.Packs != nil {
		for _, pack := range *capacity.Packs {
			used += pack.Used
		}
	}
	return used
}

func presenceAliveViews(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry) []orchd.AgentView {
	live := make([]orchd.AgentView, 0, len(views))
	for _, view := range views {
		if view.EndedAt == nil && types.NotDead(presence[view.Id]) {
			live = append(live, view)
		}
	}
	return live
}

// LiveSpawnCounts counts live agents by their non-null orch space.
func LiveSpawnCounts(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry) map[string]float64 {
	counts := make(map[string]float64)
	for _, view := range presenceAliveViews(views, presence) {
		if view.Environment.Space != nil {
			counts[*view.Environment.Space]++
		}
	}
	return counts
}

func rootAgent(view orchd.AgentView, views map[string]orchd.AgentView) CapacityRoot {
	if declared, ok := views[view.RootAgentId]; ok {
		return CapacityRoot{ID: declared.Id, Name: declared.Name}
	}
	seen := map[string]bool{view.Id: true}
	current := view
	for current.SpawnedBy != nil && !seen[*current.SpawnedBy] {
		seen[*current.SpawnedBy] = true
		parent, ok := views[*current.SpawnedBy]
		if !ok {
			break
		}
		current = parent
	}
	name := current.Name
	if current.Id == view.Id {
		name = view.Name
	}
	return CapacityRoot{ID: view.RootAgentId, Name: name}
}

// FleetCapacity computes every pack and space plus the given host's own total.
func FleetCapacityOf(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry, settings CapacitySettings, host orchd.HostIdentity) HeldCapacity {
	live := presenceAliveViews(views, presence)
	packsByRoot := make(map[string]CapacityPack)
	members := make(map[string]map[string]float64)
	for _, view := range live {
		root := rootAgent(view, views)
		pack := packsByRoot[root.ID]
		pack.Root, pack.Cap, pack.Used = root, settings.Fleet.MaxAgentsPerPack, pack.Used+1
		packsByRoot[root.ID] = pack
		bySpace := members[root.ID]
		if bySpace == nil {
			bySpace = make(map[string]float64)
			members[root.ID] = bySpace
		}
		key := "null"
		if view.Environment.Space != nil {
			key = *view.Environment.Space
		}
		bySpace[key]++
	}
	packs := make([]CapacityPack, 0, len(packsByRoot))
	for _, pack := range packsByRoot {
		packs = append(packs, pack)
	}
	sort.Slice(packs, func(i, j int) bool { return packs[i].Root.ID < packs[j].Root.ID })
	counts := LiveSpawnCounts(views, presence)
	spaceIDs := make([]string, 0, len(counts))
	for id := range counts {
		spaceIDs = append(spaceIDs, id)
	}
	sort.Strings(spaceIDs)
	spaces := make([]CapacitySpace, 0, len(spaceIDs))
	for _, id := range spaceIDs {
		name := shared.SpaceName(&id, settings.Spaces)
		cap := settings.Fleet.MaxAgentsPerSpace[id]
		capPtr := &cap
		if _, ok := settings.Fleet.MaxAgentsPerSpace[id]; !ok {
			capPtr = nil
		}
		spaces = append(spaces, CapacitySpace{Name: *name, Used: counts[id], Cap: capPtr})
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
	if scope.PackRootID.Present && scope.PackRootID.Value != nil {
		packs = make([]CapacityPack, 0, 1)
		for _, pack := range held.Packs {
			if pack.Root.ID == *scope.PackRootID.Value {
				packs = append(packs, pack)
			}
		}
	} else if scope.PackSpace.Present {
		packs = make([]CapacityPack, 0, len(held.Packs))
		for _, pack := range held.Packs {
			key := "null"
			if scope.PackSpace.Value != nil {
				key = *scope.PackSpace.Value
			}
			if used := held.MembersBySpace[pack.Root.ID][key]; used != 0 {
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
func FormatCapacityLine(capacity FleetCapacity, selfID *string) string {
	packs := make([]CapacityPack, 0, len(capacity.Packs))
	for _, pack := range capacity.Packs {
		if (selfID != nil && pack.Root.ID == *selfID) || pack.Used > 1 {
			packs = append(packs, pack)
		}
	}
	sort.Slice(packs, func(i, j int) bool {
		aSelf := selfID != nil && packs[i].Root.ID == *selfID
		bSelf := selfID != nil && packs[j].Root.ID == *selfID
		if aSelf != bSelf {
			return aSelf
		}
		return packs[i].Root.ID < packs[j].Root.ID
	})
	lines := make([]string, 0, len(packs)+len(capacity.Spaces)+1)
	for _, pack := range packs {
		name := pack.Root.Name
		if selfID != nil && pack.Root.ID == *selfID {
			name = "you"
		}
		lines = append(lines, formatCapacityNumber("pack "+name, pack.Used, &pack.Cap))
	}
	for _, entry := range capacity.Spaces {
		lines = append(lines, formatCapacityNumber("space "+entry.Name, entry.Used, entry.Cap))
	}
	lines = append(lines, formatCapacityNumber("host "+capacity.Total.Host, capacity.Total.Used, capacity.Total.Cap))
	return joinCapacity(lines)
}

func formatCapacityNumber(label string, used float64, cap *float64) string {
	capText := "unlimited"
	if cap != nil {
		capText = numberText(*cap)
	}
	return label + " " + numberText(used) + "/" + capText
}

func numberText(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func joinCapacity(lines []string) string {
	return strings.Join(lines, " - ")
}
