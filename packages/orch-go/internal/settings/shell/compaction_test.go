package shell_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fixedSettings is a settings manager that holds one value.
type fixedSettings struct {
	settings types.OrchSettings
}

func (fixedSettings) File() types.SettingsFilePath { return "settings.json" }

func (fixedSettings) Scope() types.SettingsScope { return types.GlobalSettingsScope{} }

func (f fixedSettings) Current() (types.OrchSettings, error) { return f.settings, nil }

func (f fixedSettings) CurrentOrNull() (*types.OrchSettings, error) { return &f.settings, nil }

func (fixedSettings) Effective() types.TunedSettings { return types.TunedSettings{} }

func (fixedSettings) Text() (orchd.Optional[string], error) { return orchd.Optional[string]{}, nil }
func (fixedSettings) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}

func (f fixedSettings) Reload() (*types.OrchSettings, error) { return &f.settings, nil }

func (fixedSettings) Update(context.Context, func(current orchd.Optional[string]) (string, error)) error {
	return nil
}

func TestWithPairSetsAPair(t *testing.T) {
	table := types.CompactionTable{"claude": {"opus": 100}}
	tokens := 200.0
	got := shell.XWithPair(table, "claude", "sonnet", &tokens)
	want := types.CompactionTable{"claude": {"opus": 100, "sonnet": 200}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("withPair = %v, want %v", got, want)
	}
	if len(table["claude"]) != 1 {
		t.Fatal("withPair changed its table")
	}
}

func TestWithPairDropsAPairAndTheHarnessWhenItEmpties(t *testing.T) {
	table := types.CompactionTable{"claude": {"opus": 100}, "codex": {"gpt": 5}}
	got := shell.XWithPair(table, "claude", "opus", nil)
	want := types.CompactionTable{"codex": {"gpt": 5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("withPair = %v, want %v", got, want)
	}
}

func TestModelNoteShowsAliasesAndThePoint(t *testing.T) {
	tokens := 150.0
	cases := []struct {
		aliases []string
		listed  bool
		tokens  *float64
		want    string
	}{
		{nil, false, &tokens, "150 · not a model the harness runs; unused"},
		{nil, false, nil, "harness default · not a model the harness runs; unused"},
		{[]string{"opus-latest", "opus"}, true, &tokens, "opus-latest, opus · 150"},
		{[]string{}, true, nil, "harness default"},
	}
	for _, c := range cases {
		if got := shell.XModelNote(c.aliases, c.listed, c.tokens); got != c.want {
			t.Errorf("modelNote(%v, %v) = %q, want %q", c.aliases, c.listed, got, c.want)
		}
	}
}

func TestTokensRefusalAcceptsEmptyAndWholePositiveCounts(t *testing.T) {
	for _, input := range []string{"", "   ", "1", " 120000 "} {
		if got := shell.XTokensRefusal(input); got.Set {
			t.Errorf("tokensRefusal(%q) = %q, want none", input, got.Value)
		}
	}
	for _, input := range []string{"0", "-5", "1.5", "many"} {
		if got := shell.XTokensRefusal(input); !got.Set || got.Value == "" {
			t.Errorf("tokensRefusal(%q) accepted it", input)
		}
	}
}

func TestEditCompactionCancelsWhenNoEnabledHarnessTakesAPoint(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	layers := shell.SettingsLayers{Registry: reg, Global: fixedSettings{}}
	session := &shell.Session{Layers: layers, Save: shell.GlobalSaveMode{}, Edit: shell.XEditFile(layers, shell.GlobalSaveMode{})}
	offers := composition.HarnessOffers(func(context.Context, []types.AdapterId) ([]composition.HarnessOffer, error) {
		return []composition.HarnessOffer{{Id: "claude", Compaction: false}}, nil
	})
	if err := shell.XEditCompaction(context.Background(), session, offers, types.EditingState{Mode: "editing"}); err != nil {
		t.Fatal(err)
	}
	if !session.Status.Set || session.Status.Value != "no enabled harness takes a compaction point" {
		t.Fatalf("status = %v", session.Status)
	}
}
