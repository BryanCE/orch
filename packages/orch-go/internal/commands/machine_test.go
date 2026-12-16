package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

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
	probes := commands.SetupProbes(types.DaemonClient{Settings: settings.InMemorySettingsManager(reg, orchd.Optional[string]{}, "settings.json")}, orchd.Optional[string]{})
	if probes.Offers == nil || probes.Plexers == nil {
		t.Fatal("SetupProbes left a question unanswered")
	}
}

func TestJSONLine(t *testing.T) {
	if got := orchjson.Text(map[string]any{"a": "<b>"}, false) + "\n"; got != "{\"a\":\"<b>\"}\n" {
		t.Fatalf("JSONLine = %q", got)
	}
}
