package verbs_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func fixtureSections() []orchd.ModelsHarnessOutput {
	label := "Big One"
	return []orchd.ModelsHarnessOutput{{
		Id: types.AdapterId("pi"),
		Models: []orchd.ModelsRowOutput{
			{Index: 1, Spec: "a/one", Label: label, Default: true},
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
	sections := verbs.BuildSections([]types.AdapterId{types.AdapterId("pi")}, settings, orchd.Optional[string]{}, read)
	if len(sections) != 1 || len(sections[0].Models) != 2 || sections[0].Models[0].Index != 1 || sections[0].Models[1].Index != 2 {
		t.Fatalf("got %+v", sections)
	}
	found := verbs.BuildSections([]types.AdapterId{types.AdapterId("pi")}, settings, orchd.Some("BIG"), read)
	if len(found[0].Models) != 1 || found[0].Models[0].Spec != "a/one" {
		t.Fatalf("search: %+v", found)
	}
}

func TestRenderSections(t *testing.T) {
	text := verbs.RenderSections(fixtureSections())
	if !strings.HasPrefix(text, "pi  (default (none))\n") || !strings.Contains(text, "default") || !strings.HasSuffix(text, "\n") {
		t.Fatalf("got %q", text)
	}
	empty := verbs.RenderSections([]orchd.ModelsHarnessOutput{{Id: types.AdapterId("omp")}})
	if empty != "omp  (default (none))\n  no models listed\n" {
		t.Fatalf("got %q", empty)
	}
}

func TestPickedSpec(t *testing.T) {
	sections := fixtureSections()
	if got, err := verbs.PickedSpec(sections, "2"); err != nil || got != "a/two" {
		t.Fatalf("index: %q %v", got, err)
	}
	if got, err := verbs.PickedSpec(sections, "a/one"); err != nil || got != "a/one" {
		t.Fatalf("spec: %q %v", got, err)
	}
}

func TestPickedSpecRefuses(t *testing.T) {
	sections := fixtureSections()
	doubled := append(sections, sections...)
	for _, refused := range []struct {
		sections []orchd.ModelsHarnessOutput
		pick     string
		want     string
	}{
		{sections, "9", "out of range"},
		{sections, "zzz", "--pick=zzz matched no listed model"},
		{doubled, "1", "ambiguous across 2 harnesses"},
		{doubled, "a/one", "is offered by pi, pi"},
	} {
		if _, err := verbs.PickedSpec(refused.sections, refused.pick); err == nil || !strings.Contains(err.Error(), refused.want) {
			t.Errorf("%s: %v, want %q", refused.pick, err, refused.want)
		}
	}
}
