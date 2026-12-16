package verbs

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func fixtureSections() []orchd.ModelsHarnessOutput {
	label := "Big One"
	return []orchd.ModelsHarnessOutput{{
		Id:        types.AdapterId("pi"),
		Preferred: []string{"a/one"},
		Models: []orchd.ModelsRowOutput{
			{Index: 1, Spec: "a/one", Label: label, Default: true, Preferred: true},
			{Index: 2, Spec: "a/two"},
		},
	}}
}

func TestBuildSections(t *testing.T) {
	label := "Big One"
	read := func(id types.AdapterId) []types.HarnessModel {
		return []types.HarnessModel{{Spec: "a/one", Label: label}, {Spec: "a/two"}}
	}
	settings := types.OrchSettings{}
	settings.Models.Preferred = map[types.AdapterId][]string{orchd.Claude: nil, orchd.Codex: nil, orchd.Omp: nil, orchd.Opencode: nil, types.AdapterId("pi"): {"a/one"}}
	sections := BuildSections([]types.AdapterId{types.AdapterId("pi")}, settings, types.ModelFilters{}, read)
	if len(sections) != 1 || len(sections[0].Models) != 2 || sections[0].Models[0].Index != 1 || !sections[0].Models[0].Preferred || sections[0].Models[1].Preferred {
		t.Fatalf("got %+v", sections)
	}
	quick := BuildSections([]types.AdapterId{types.AdapterId("pi")}, settings, types.ModelFilters{QuicklistOnly: true}, read)
	if len(quick[0].Models) != 1 {
		t.Fatalf("quicklist: %+v", quick)
	}
	search := "BIG"
	found := BuildSections([]types.AdapterId{types.AdapterId("pi")}, settings, types.ModelFilters{Search: orchd.Some(search)}, read)
	if len(found[0].Models) != 1 || found[0].Models[0].Spec != "a/one" {
		t.Fatalf("search: %+v", found)
	}
}

func TestRenderSections(t *testing.T) {
	text := RenderSections(fixtureSections())
	if !strings.HasPrefix(text, "pi  (default (none), picker 1)\n") || !strings.Contains(text, "default,picker") || !strings.HasSuffix(text, "\n") {
		t.Fatalf("got %q", text)
	}
	empty := RenderSections([]orchd.ModelsHarnessOutput{{Id: types.AdapterId("omp")}})
	if empty != "omp  (default (none), picker none)\n  no models listed\n" {
		t.Fatalf("got %q", empty)
	}
}

func TestPickedSpec(t *testing.T) {
	sections := fixtureSections()
	if got, err := PickedSpec(sections, "2"); err != nil || got != "a/two" {
		t.Fatalf("index: %q %v", got, err)
	}
	if _, err := PickedSpec(sections, "9"); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("range: %v", err)
	}
	if got, err := PickedSpec(sections, "a/one"); err != nil || got != "a/one" {
		t.Fatalf("spec: %q %v", got, err)
	}
	if _, err := PickedSpec(sections, "zzz"); err == nil || err.Error() != "--pick=zzz matched no listed model" {
		t.Fatalf("none: %v", err)
	}
	if _, err := PickedSpec(append(sections, sections...), "1"); err == nil || !strings.Contains(err.Error(), "ambiguous across 2 harnesses") {
		t.Fatalf("ambiguous: %v", err)
	}
	if _, err := PickedSpec(append(sections, sections...), "a/one"); err == nil || !strings.Contains(err.Error(), "is offered by pi, pi") {
		t.Fatalf("offered: %v", err)
	}
}
