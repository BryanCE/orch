package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckSkillLinks(t *testing.T) {
	if got := CheckSkillLinks(nil, os.DirFS(t.TempDir()), func(string) string { return "" }); got.Status != types.CheckStatusSkip || got.Detail != "no settings.json; orch has installed no skills" {
		t.Fatalf("nil settings: %#v", got)
	}
	settings := &types.OrchSettings{}
	settings.Skills.Install = true
	settings.Skills.Store = "store"
	settings.Skills.Link = []string{"harness"}
	root := t.TempDir()
	files := os.DirFS(root)
	if got := CheckSkillLinks(settings, files, func(string) string { return root }); got.Status != types.CheckStatusSkip || got.Detail != "this build packaged no skills" {
		t.Fatalf("empty package: %#v", got)
	}
	if err := os.MkdirAll(filepath.Join(root, "skills", "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "SKILL.md"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := CheckSkillLinks(settings, files, func(string) string { return root })
	if got.Status != types.CheckStatusWarn || got.Fix == nil || !strings.Contains(got.Detail, "is missing from the store") {
		t.Fatalf("missing store: %#v", got)
	}
	if err := got.Fix.Apply(); err != nil {
		t.Fatal(err)
	}
	got = CheckSkillLinks(settings, files, func(string) string { return root })
	if got.Status != types.CheckStatusOk || got.Detail != "1 skill in store, linked into harness" {
		t.Fatalf("installed links: %#v", got)
	}
	settings.Skills.Install = false
	if got = CheckSkillLinks(settings, files, func(string) string { return root }); got.Status != types.CheckStatusSkip {
		t.Fatalf("disabled: %#v", got)
	}
}
