package commands

import (
	"context"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// panickingSettings is a settings manager whose effective settings cannot be read.
type panickingSettings struct{}

func (panickingSettings) File() types.SettingsFilePath { return "" }
func (panickingSettings) Scope() types.SettingsScope   { return types.InstallSettingsScope{} }
func (panickingSettings) Current() (types.OrchSettings, error) {
	return types.OrchSettings{}, nil
}
func (panickingSettings) CurrentOrNull() (*types.OrchSettings, error) { return nil, nil }
func (panickingSettings) Effective() types.TunedSettings              { panic("settings.json is broken") }
func (panickingSettings) Text() *string                               { return nil }
func (panickingSettings) Reload() (*types.OrchSettings, error)        { return nil, nil }
func (panickingSettings) Update(context.Context, func(current *string) string) error {
	return nil
}

func TestTimeoutMsFallsBackToTheDefault(t *testing.T) {
	services := types.DaemonClient{Settings: panickingSettings{}}
	want := timeoutOf(settings.SettingsDefaults(), "machine_ms")
	if got := TimeoutMs(services, "machine_ms"); got != want {
		t.Fatalf("TimeoutMs = %d, want the default %d", got, want)
	}
}

func TestSetupProbesAnswersBothQuestions(t *testing.T) {
	probes := SetupProbes(types.DaemonClient{Settings: panickingSettings{}}, nil)
	if probes.Offers == nil || probes.Plexers == nil {
		t.Fatal("SetupProbes left a question unanswered")
	}
}

func TestStringSet(t *testing.T) {
	set := stringSet([]string{"a", "b", "a"})
	if len(set) != 2 {
		t.Fatalf("stringSet = %v", set)
	}
}

func TestLogFieldsAndJSONLine(t *testing.T) {
	fields := orchlog.Fields(map[string]any{"target": "k", "handle": nil})
	if string(fields["target"]) != `"k"` || string(fields["handle"]) != "null" {
		t.Fatalf("LogFields = %v", fields)
	}
	if got := orchjson.Text(map[string]any{"a": "<b>"}, false) + "\n"; got != "{\"a\":\"<b>\"}\n" {
		t.Fatalf("JSONLine = %q", got)
	}
}
