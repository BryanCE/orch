package setup_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
)

func TestSkillHelpersAndInstall(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "pkg")
	writeNestedSkillFixture(t, pkg)
	getenv := skillTestGetenv(root)
	checkSkillRootAndNames(t, getenv, root, pkg)
	placements := checkSkillInstall(t, getenv, pkg)
	link := filepath.Join(root, "harness", "skills", "alpha")
	checkSkillLinkAndDigest(t, root, link)
	checkSkillPlacementText(t, root, placements, link)
}

func writeNestedSkillFixture(t *testing.T, pkg string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(pkg, "skills", "alpha", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "skills", "alpha", "nested", "SKILL.md"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func skillTestGetenv(root string) func(string) string {
	return func(key string) string {
		if key == "HOME" {
			return root
		}
		return ""
	}
}

func checkSkillRootAndNames(t *testing.T, getenv func(string) string, root, pkg string) {
	t.Helper()
	if got := setup.ResolveSkillRoot(getenv, "~/store"); got != filepath.Join(root, "store") {
		t.Fatal(got)
	}
	if names := setup.PackagedSkillNames(os.DirFS(pkg)); len(names) != 1 || names[0] != "alpha" {
		t.Fatalf("names %v", names)
	}
}

func checkSkillInstall(t *testing.T, getenv func(string) string, pkg string) []setup.SkillPlacement {
	t.Helper()
	placements, err := setup.InstallSkills(getenv, setup.SkillRoots{Store: "~/store", Link: []string{"~/harness/skills"}}, os.DirFS(pkg))
	if err != nil {
		t.Fatal(err)
	}
	if len(placements) != 2 || placements[1].Target == "" {
		t.Fatalf("placements %#v", placements)
	}
	return placements
}

func checkSkillLinkAndDigest(t *testing.T, root, link string) {
	t.Helper()
	if target := setup.SkillLinkTarget(link); target == nil || *target != filepath.Join(root, "store", "alpha") {
		t.Fatalf("target %v", target)
	}
	digest, err := setup.SkillDigest(filepath.Join(root, "store", "alpha"))
	if err != nil || len(digest) != 12 {
		t.Fatalf("digest %s %v", digest, err)
	}
}

func checkSkillPlacementText(t *testing.T, root string, placements []setup.SkillPlacement, link string) {
	t.Helper()
	if got := setup.DescribeSkillPlacement(placements[0]); got != filepath.Join(root, "store", "alpha") {
		t.Fatal(got)
	}
	if got := setup.DescribeSkillPlacement(placements[1]); got != link+" → "+filepath.Join(root, "store", "alpha") {
		t.Fatal(got)
	}
}
