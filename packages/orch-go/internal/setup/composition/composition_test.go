package composition_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestResolveProviderSetReadsTheFlag(t *testing.T) {
	ids := []types.AdapterId{"pi", "claude", "codex"}
	got, err := composition.ResolveProviderSet("adapter", "--harness", orchd.Some(" pi, claude ,pi"), ids, false, nil)
	if err != nil || len(got) != 2 || got[0] != "pi" || got[1] != "claude" {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := composition.ResolveProviderSet("adapter", "--harness", orchd.Some(" , "), ids, false, nil); err == nil {
		t.Fatal("an empty flag was accepted")
	}
	if _, err := composition.ResolveProviderSet("adapter", "--harness", orchd.Optional[string]{}, ids, false, nil); err == nil {
		t.Fatal("a non-interactive run with no flag was accepted")
	}
}

func TestResolveProviderSetPromptsWhenInteractive(t *testing.T) {
	ids := []types.AdapterId{"pi", "claude"}
	got, err := composition.ResolveProviderSet("adapter", "--harness", orchd.Optional[string]{}, ids, true, func([]types.AdapterId) ([]types.AdapterId, error) { return ids[:1], nil })
	if err != nil || len(got) != 1 || got[0] != "pi" {
		t.Fatalf("got %v, %v", got, err)
	}
	cancelled, err := composition.ResolveProviderSet("adapter", "--harness", orchd.Optional[string]{}, ids, true, func([]types.AdapterId) ([]types.AdapterId, error) { return nil, nil })
	if err != nil || cancelled != nil {
		t.Fatalf("cancel = %v, %v", cancelled, err)
	}
	if _, err := composition.ResolveProviderSet("adapter", "--harness", orchd.Optional[string]{}, ids, true, func([]types.AdapterId) ([]types.AdapterId, error) { return []types.AdapterId{}, nil }); err == nil {
		t.Fatal("an empty pick was accepted")
	}
}

func TestResolveActiveDefault(t *testing.T) {
	asked := false
	pick := func([]types.AdapterId) (types.AdapterId, bool, error) {
		asked = true
		return "claude", true, nil
	}
	got, ok, err := composition.ResolveActiveDefault([]types.AdapterId{"pi"}, false, true, pick)
	if err != nil || !ok || got != "pi" || asked {
		t.Fatalf("a sole member: %v %v %v", got, ok, err)
	}
	got, _, _ = composition.ResolveActiveDefault([]types.AdapterId{"pi", "claude"}, true, true, pick)
	if got != "pi" || asked {
		t.Fatal("a flag still asked")
	}
	got, _, _ = composition.ResolveActiveDefault([]types.AdapterId{"pi", "claude"}, false, false, pick)
	if got != "pi" || asked {
		t.Fatal("a non-interactive run asked")
	}
	got, ok, _ = composition.ResolveActiveDefault([]types.AdapterId{"pi", "claude"}, false, true, pick)
	if got != "claude" || !ok || !asked {
		t.Fatal("an interactive run did not ask")
	}
}

func TestResolveModelAssignments(t *testing.T) {
	one := []types.AdapterId{"pi"}
	two := []types.AdapterId{"pi", "claude"}
	got, err := composition.ResolveModelAssignments([]string{"gpt"}, one)
	if err != nil || got["pi"] != "gpt" {
		t.Fatalf("a bare model for one harness: %v %v", got, err)
	}
	got, err = composition.ResolveModelAssignments([]string{"claude=opus", "pi=gpt"}, two)
	if err != nil || got["claude"] != "opus" || got["pi"] != "gpt" {
		t.Fatalf("named models: %v %v", got, err)
	}
	for name, flags := range map[string][]string{
		"ambiguous":  {"gpt"},
		"unselected": {"codex=x"},
		"empty":      {"pi="},
		"twice":      {"pi=a", "pi=b"},
	} {
		if _, err := composition.ResolveModelAssignments(flags, two); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
	if got, err := composition.ResolveModelAssignments(nil, two); err != nil || len(got) != 0 {
		t.Fatalf("no flags: %v %v", got, err)
	}
}

func TestModelListsNote(t *testing.T) {
	if got := composition.ModelListsNote(nil, nil); got != "  picker: none, allowed: all offered" {
		t.Fatalf("note = %q", got)
	}
	if got := composition.ModelListsNote([]string{"a"}, []string{"a", "b"}); got != "  picker: 1, allowed: 2" {
		t.Fatalf("note = %q", got)
	}
}

func TestEmptyCatalogueHintNamesTheHarness(t *testing.T) {
	hint := composition.EmptyCatalogueHint("pi", orchd.Optional[string]{})
	if len(hint) == 0 || hint[:len("Hey - pi is installed")] != "Hey - pi is installed" {
		t.Fatalf("hint = %q", hint)
	}
}

func TestCompositionUnrecorded(t *testing.T) {
	if !composition.CompositionUnrecorded(nil) {
		t.Fatal("an absent file is unrecorded")
	}
	if !composition.CompositionUnrecorded(&types.OrchSettings{}) {
		t.Fatal("settings with no default adapter are unrecorded")
	}
	adapter := types.AdapterId("pi")
	current := types.OrchSettings{}
	current.Defaults.Adapter = orchd.Some(adapter)
	if composition.CompositionUnrecorded(&current) {
		t.Fatal("settings with a default adapter are recorded")
	}
}
