package commands

import (
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSetupProbesAnswersBothQuestions(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	probes := SetupProbes(types.DaemonClient{Settings: settings.InMemorySettingsManager(reg, nil, "settings.json")}, nil)
	if probes.Offers == nil || probes.Plexers == nil {
		t.Fatal("SetupProbes left a question unanswered")
	}
}

func TestJSONLine(t *testing.T) {
	if got := orchjson.Text(map[string]any{"a": "<b>"}, false) + "\n"; got != "{\"a\":\"<b>\"}\n" {
		t.Fatalf("JSONLine = %q", got)
	}
}
