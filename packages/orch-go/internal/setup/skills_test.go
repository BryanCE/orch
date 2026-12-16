package setup_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestSkillsParity(t *testing.T) {
	for _, c := range parity.LiveCalls(t, "scripts/parity/setup/skills.ts") {
		switch c.Fn {
		case "ResolveSkillRoot":
			parity.Same(t, c, setup.ResolveSkillRoot(func(string) string { return "" }, parity.Arg[string](t, c, 0)))
		case "PackagedSkillNames":
			checkPackagedSkillNames(t, c)
		case "SkillLinkTarget":
			checkSkillLinkTarget(t, c)
		case "InstallSkills":
			checkInstallSkillsParity(t, c)
		case "SkillDigest":
			checkSkillDigestParity(t, c)
		case "DescribeSkillPlacement":
			parity.Same(t, c, setup.DescribeSkillPlacement(parity.Arg[setup.SkillPlacement](t, c, 0)))
		default:
			t.Fatalf("unknown parity function %s", c.Fn)
		}
	}
}

func checkPackagedSkillNames(t *testing.T, c parity.Call) {
	pkg := parity.Arg[string](t, c, 0)
	if err := os.MkdirAll(filepath.Join(pkg, "skills", "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	parity.Same(t, c, setup.PackagedSkillNames(os.DirFS(pkg)))
}

func checkSkillLinkTarget(t *testing.T, c parity.Call) {
	entry := parity.Arg[string](t, c, 0)
	if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(filepath.Dir(filepath.Dir(entry)), "store", "alpha")
	if err := util.LinkDir(target, entry); err != nil {
		t.Fatal(err)
	}
	parity.Same(t, c, setup.SkillLinkTarget(entry))
}

func checkInstallSkillsParity(t *testing.T, c parity.Call) {
	roots := parity.Arg[setup.SkillRoots](t, c, 0)
	pkg := parity.Arg[string](t, c, 1)
	if err := os.MkdirAll(filepath.Join(pkg, "skills", "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "skills", "alpha", "SKILL.md"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := setup.InstallSkills(func(string) string { return "" }, roots, os.DirFS(pkg))
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, c, got)
}

func checkSkillDigestParity(t *testing.T, c parity.Call) {
	dir := parity.Arg[string](t, c, 0)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := setup.SkillDigest(dir)
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, c, got)
}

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
