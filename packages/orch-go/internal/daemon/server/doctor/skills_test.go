package doctor_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// writeAlphaSkill packages one skill, alpha, under root.
func writeAlphaSkill(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "skills", "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "SKILL.md"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// wantSkillCheck fails the test when a skill check has another status, or another detail when one is wanted.
func wantSkillCheck(t *testing.T, what string, got types.CheckResult, status types.CheckStatus, detail string) {
	t.Helper()
	if got.Status != status || (detail != "" && got.Detail != detail) {
		t.Fatalf("%s: %#v", what, got)
	}
}

func TestCheckSkillLinks(t *testing.T) {
	wantSkillCheck(t, "nil settings", doctor.CheckSkillLinks(nil, os.DirFS(t.TempDir()), func(string) string { return "" }), types.CheckStatusSkip, "no settings.json; orch has installed no skills")
	settings := &types.OrchSettings{}
	settings.Skills.Install = true
	settings.Skills.Store = "store"
	settings.Skills.Link = []string{"harness"}
	root := t.TempDir()
	home := func(string) string { return root }
	files := os.DirFS(root)
	wantSkillCheck(t, "empty package", doctor.CheckSkillLinks(settings, files, home), types.CheckStatusSkip, "this build packaged no skills")
	writeAlphaSkill(t, root)
	got := doctor.CheckSkillLinks(settings, files, home)
	if got.Status != types.CheckStatusWarn || got.Fix == nil || !strings.Contains(got.Detail, "is missing from the store") {
		t.Fatalf("missing store: %#v", got)
	}
	if err := got.Apply(); err != nil {
		t.Fatal(err)
	}
	wantSkillCheck(t, "installed links", doctor.CheckSkillLinks(settings, files, home), types.CheckStatusOk, "1 skill in store, linked into harness")
	settings.Skills.Install = false
	wantSkillCheck(t, "disabled", doctor.CheckSkillLinks(settings, files, home), types.CheckStatusSkip, "")
}

func TestCheckSkillLinksNamesWhyAHarnessEntryIsNotALinkIntoTheStore(t *testing.T) {
	root := t.TempDir()
	home := func(string) string { return root }
	settings := &types.OrchSettings{}
	settings.Skills.Install = true
	settings.Skills.Store = "store"
	settings.Skills.Link = []string{"harness"}
	writeAlphaSkill(t, root)
	files := os.DirFS(root)
	if _, err := setup.InstallSkills(home, setup.SkillRoots{Store: "store", Link: []string{"harness"}}, files); err != nil {
		t.Fatal(err)
	}
	stored := filepath.Join(setup.ResolveSkillRoot(home, "store"), "alpha")
	entry := filepath.Join(setup.ResolveSkillRoot(home, "harness"), "alpha")
	elsewhere := filepath.Join(root, "elsewhere")
	if err := os.Mkdir(elsewhere, 0o755); err != nil {
		t.Fatal(err)
	}
	defects := []struct {
		name    string
		replace func() error
		want    string
	}{
		{"missing", func() error { return nil }, entry + " is missing"},
		{"real directory", func() error { return os.Mkdir(entry, 0o755) }, entry + " is a real directory, not a link into the store"},
		{"other target", func() error { return util.LinkDir(run.Exec, elsewhere, entry) }, entry + " points at " + elsewhere + ", not " + stored},
	}
	for _, defect := range defects {
		t.Run(defect.name, func(t *testing.T) {
			if err := os.RemoveAll(entry); err != nil {
				t.Fatal(err)
			}
			if err := defect.replace(); err != nil {
				t.Fatal(err)
			}
			got := doctor.CheckSkillLinks(settings, files, home)
			if got.Status != types.CheckStatusWarn || got.Detail != defect.want+"; fix: orch settings skills --skills" {
				t.Fatalf("check = %#v, want detail %q", got, defect.want)
			}
		})
	}
}
