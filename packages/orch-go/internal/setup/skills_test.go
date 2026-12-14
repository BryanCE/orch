package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSkillsParity(t *testing.T) {
	for _, c := range parity.LiveCalls(t, "scripts/parity/setup/skills.ts") {
		switch c.Fn {
		case "ResolveSkillRoot":
			parity.Same(t, c, ResolveSkillRoot(func(string) string { return "" }, parity.Arg[string](t, c, 0)))
		case "PackagedSkillNames":
			pkg := parity.Arg[string](t, c, 0)
			if err := os.MkdirAll(filepath.Join(pkg, "skills", "alpha"), 0o755); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, PackagedSkillNames(os.DirFS(pkg)))
		case "SkillLinkTarget":
			entry := parity.Arg[string](t, c, 0)
			if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(filepath.Dir(filepath.Dir(entry)), "store", "alpha")
			if err := os.Symlink(target, entry); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, SkillLinkTarget(entry))
		case "InstallSkills":
			roots := parity.Arg[SkillRoots](t, c, 0)
			pkg := parity.Arg[string](t, c, 1)
			if err := os.MkdirAll(filepath.Join(pkg, "skills", "alpha"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(pkg, "skills", "alpha", "SKILL.md"), []byte("hello"), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := InstallSkills(func(string) string { return "" }, roots, os.DirFS(pkg))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		case "SkillDigest":
			dir := parity.Arg[string](t, c, 0)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("hello"), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := SkillDigest(dir)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		case "DescribeSkillPlacement":
			parity.Same(t, c, DescribeSkillPlacement(parity.Arg[skillPlacement](t, c, 0)))
		default:
			t.Fatalf("unknown parity function %s", c.Fn)
		}
	}
}

func TestSkillHelpersAndInstall(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "pkg")
	if err := os.MkdirAll(filepath.Join(pkg, "skills", "alpha", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "skills", "alpha", "nested", "SKILL.md"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	getenv := func(key string) string {
		if key == "HOME" {
			return root
		}
		return ""
	}
	if got := ResolveSkillRoot(getenv, "~/store"); got != filepath.Join(root, "store") {
		t.Fatal(got)
	}
	if names := PackagedSkillNames(os.DirFS(pkg)); len(names) != 1 || names[0] != "alpha" {
		t.Fatalf("names %v", names)
	}
	placements, err := InstallSkills(getenv, SkillRoots{Store: "~/store", Link: []string{"~/harness/skills"}}, os.DirFS(pkg))
	if err != nil {
		t.Fatal(err)
	}
	if len(placements) != 2 || placements[1].Target == nil {
		t.Fatalf("placements %#v", placements)
	}
	link := filepath.Join(root, "harness", "skills", "alpha")
	if target := SkillLinkTarget(link); target == nil || *target != filepath.Join(root, "store", "alpha") {
		t.Fatalf("target %v", target)
	}
	digest, err := SkillDigest(filepath.Join(root, "store", "alpha"))
	if err != nil || len(digest) != 12 {
		t.Fatalf("digest %s %v", digest, err)
	}
	if got := DescribeSkillPlacement(placements[0]); got != filepath.Join(root, "store", "alpha") {
		t.Fatal(got)
	}
	if got := DescribeSkillPlacement(placements[1]); got != link+" → "+filepath.Join(root, "store", "alpha") {
		t.Fatal(got)
	}
}
