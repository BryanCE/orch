package agent_test

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAgentToolsParity(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	settingsText := `{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"},"fleet":{"worker_peer_tools":false}}`
	settingsManager := settings.InMemorySettingsManager(reg, orchd.Some(settingsText), types.SettingsFilePath("/work/project/settings.json"))
	for _, call := range parity.Calls(t, "scripts/parity/agent/tools.ts") {
		harness := newAgentToolsHarness()
		identity := types.HarnessIdentity{AgentID: "pi", SettleEvent: "agent_settled"}
		presence := agent.CreateAgentPresence(agent.NewPresenceOptions(identity, nil, logtest.Discard{}))
		options := types.AgentToolsOptions{Identity: identity, Worker: true}
		if err := agent.RegisterAgentTools(harness, presence, options, settingsManager); err != nil {
			t.Fatal(err)
		}
		type toolRecord struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			Parameters  json.RawMessage `json:"parameters"`
		}
		registered := make([]toolRecord, 0, len(harness.tools))
		for _, tool := range harness.tools {
			registered = append(registered, toolRecord{
				Name:        tool.Name(),
				Description: tool.Description(),
				Parameters:  tool.Parameters(),
			})
		}
		sort.Slice(registered, func(i, j int) bool { return registered[i].Name < registered[j].Name })
		parity.Same(t, call, registered)
	}
}
