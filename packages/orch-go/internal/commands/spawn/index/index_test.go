package index_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAnswerNoEnvironmentRole(t *testing.T) {
	var buffer bytes.Buffer
	out := output.New(&buffer)
	index.AnswerNoEnvironmentRole(out, true, "no pane role")
	if got, want := buffer.String(), "{\"outcome\":\"answer\",\"reason\":\"no-environment-role\",\"text\":\"no pane role\"}\n"; got != want {
		t.Fatalf("json answer = %q, want %q", got, want)
	}
	buffer.Reset()
	index.AnswerNoEnvironmentRole(out, false, "no pane role")
	if got := buffer.String(); got != "no pane role\n" {
		t.Fatalf("text answer = %q", got)
	}
}

func TestLaunchBudgetMs(t *testing.T) {
	var settings types.OrchSettings
	settings.Timeouts.AdapterCommandMS = 100
	settings.Worktrees.TimeoutMs = 7
	if got := index.LaunchBudgetMs(settings, 3, false); got != 300 {
		t.Fatalf("LaunchBudgetMs = %d", got)
	}
	if got := index.LaunchBudgetMs(settings, 3, true); got != 321 {
		t.Fatalf("LaunchBudgetMs with worktrees = %d", got)
	}
}

func tiledOf(t *testing.T) orchd.TileResultTiled {
	t.Helper()
	var tiled orchd.TileResultTiled
	source := `{"outcome":"tiled","tab":"work","agent":{"handle":"%3","key":"k3","name":"one","harness":"pi"},"harness":{"takesModel":false},"layout":[{"handle":"%3","name":"one","size":"50%"},{"handle":"%12","name":"é","size":"50%"}]}`
	if err := json.Unmarshal([]byte(source), &tiled); err != nil {
		t.Fatal(err)
	}
	return tiled
}

func TestReportTiled(t *testing.T) {
	tiled := tiledOf(t)
	var buffer bytes.Buffer
	out := output.New(&buffer)
	index.ReportTiled(out, true, tiled)
	if got, want := buffer.String(), "{\"handle\":\"%3\",\"key\":\"k3\",\"name\":\"one\",\"tab\":\"work\",\"added\":true}\n"; got != want {
		t.Fatalf("json = %q, want %q", got, want)
	}
	buffer.Reset()
	index.ReportTiled(out, false, tiled)
	want := "Added %3 (one) to group work running pi.\n\nFinal tiling:\n  %3    one   50%\n  %12   é     50%\n"
	if got := buffer.String(); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestPadEndCountsUTF16Units(t *testing.T) {
	if got := index.PadEnd("é", 3); got != "é  " {
		t.Fatalf("padEnd = %q", got)
	}
	if got := index.PadEnd("😀", 3); got != "😀 " {
		t.Fatalf("padEnd = %q", got)
	}
}

// zeroSettings is a settings manager that holds empty settings.
type zeroSettings struct{}

func (zeroSettings) File() types.SettingsFilePath { return "" }
func (zeroSettings) Scope() types.SettingsScope   { return types.GlobalSettingsScope{} }
func (zeroSettings) Current() (types.OrchSettings, error) {
	return types.OrchSettings{}, nil
}
func (zeroSettings) CurrentOrNull() (*types.OrchSettings, error) { return nil, nil }
func (zeroSettings) Effective() types.TunedSettings              { return types.TunedSettings{} }
func (zeroSettings) Text() (orchd.Optional[string], error)       { return orchd.Optional[string]{}, nil }
func (zeroSettings) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}
func (zeroSettings) Reload() (*types.OrchSettings, error) { return nil, nil }
func (zeroSettings) Update(context.Context, func(current orchd.Optional[string]) (string, error)) error {
	return nil
}

func TestCmdTileRefusesWithoutATarget(t *testing.T) {
	if err := index.CmdTile(context.Background(), output.New(&bytes.Buffer{}), types.Services{Settings: zeroSettings{}}, nil); err == nil {
		t.Fatal("tile without a tab and a name was accepted")
	}
}

func TestCmdSpawnRefusesBadFlags(t *testing.T) {
	if err := index.CmdSpawn(context.Background(), output.New(&bytes.Buffer{}), types.Services{Settings: zeroSettings{}}, []string{"--no-such-flag"}); err == nil {
		t.Fatal("an unknown flag was accepted")
	}
}
