package admission_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func settingsWithFleet() types.OrchSettings {
	var settings types.OrchSettings
	settings.Fleet.MaxAgentsPerTab = 4
	settings.Fleet.MaxAgentsPerPack = 10
	settings.Fleet.MaxDepth = 1
	settings.Fleet.MaxAgentsPerSpace = map[string]int64{"s": 2}
	return settings
}

func TestAssertTabCapacity(t *testing.T) {
	settings := settingsWithFleet()
	if err := admission.AssertTabCapacity(settings, "tab", 2, 2); err != nil {
		t.Fatalf("fits: %v", err)
	}
	err := admission.AssertTabCapacity(settings, "tab", 3, 2)
	if err == nil || !strings.Contains(err.Error(), "would put tab tab at 5/4 agents (3 placed + 2 requested; fleet.max_agents_per_tab)") {
		t.Fatalf("refusal = %v", err)
	}
}

func TestAssertSpaceCapacity(t *testing.T) {
	settings := settingsWithFleet()
	if err := admission.AssertSpaceCapacity(settings, orchd.Optional[string]{}, 9, nil, nil); err != nil {
		t.Fatalf("no space: %v", err)
	}
	space := orchd.Some("s")
	if err := admission.AssertSpaceCapacity(settings, space, 2, nil, nil); err != nil {
		t.Fatalf("fits: %v", err)
	}
	err := admission.AssertSpaceCapacity(settings, space, 3, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "fleet.max_agents_per_space.s") {
		t.Fatalf("refusal = %v", err)
	}
}

func TestSpawnPolicyErrorDepth(t *testing.T) {
	settings := settingsWithFleet()
	parent := "root"
	views := map[string]orchd.AgentView{
		"root":  {Id: "root"},
		"child": {Id: "child", SpawnedBy: orchd.Some(parent)},
	}
	spawner := "child"
	refused, err := admission.SpawnPolicyError(hoststest.Here(t), settings, orchd.Optional[string]{}, 1, views, nil, orchd.Some(spawner))
	if err != nil {
		t.Fatal(err)
	}
	if !refused.Set || !strings.HasPrefix(refused.Value, "maximum spawn depth is 1 (this spawner is at depth 1; fleet.max_depth).") {
		t.Fatalf("refused = %v", refused)
	}
}

func TestAssertSpawnPolicyAllowsBareOperator(t *testing.T) {
	if err := admission.AssertSpawnPolicy(hoststest.Here(t), settingsWithFleet(), orchd.Optional[string]{}, 1, nil, nil, orchd.Optional[string]{}); err != nil {
		t.Fatalf("operator spawn: %v", err)
	}
}

func TestClaimSpawnNames(t *testing.T) {
	names, err := admission.ClaimSpawnNames(nil, nil, []string{"alpha", "beta"}, orchd.Optional[string]{})
	if err != nil || len(names) != 2 || names[0] != "alpha" {
		t.Fatalf("names = %v, err = %v", names, err)
	}
	if _, err := admission.ClaimSpawnNames(nil, nil, []string{"Bad Name"}, orchd.Optional[string]{}); err == nil {
		t.Fatal("want a refusal for an invalid name")
	}
}

func TestAdmitSpawnRefusesInvalidPrefix(t *testing.T) {
	settings := types.SpawnSettings{Prefix: "Not Valid", Host: &types.SpawnHost{Name: "far"}}
	if err := admission.AdmitSpawn(hoststest.Here(t), settings); err == nil {
		t.Fatal("want a refusal")
	}
	settings.Prefix = "valid"
	if err := admission.AdmitSpawn(hoststest.Here(t), settings); err != nil {
		t.Fatalf("valid prefix on a linked host: %v", err)
	}
}

func TestAdmitSpawnModelsLeavesLinkedHostAlone(t *testing.T) {
	params := wire.SpawnParams{Host: orchd.Some("far"), Agents: []orchd.SpawnAgent{{Model: "m"}}}
	got, err := admission.AdmitSpawnModels(params, settingsWithFleet(), nil, "", nil)
	if err != nil || len(got.Agents) != 1 || got.Agents[0].Model != "m" {
		t.Fatalf("got = %v, err = %v", got, err)
	}
}
