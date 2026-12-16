package sumswitch_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/baseline"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
	"github.com/BryanCE/orch/packages/orch-go/tools/sumswitch"
)

const fixture = "testdata/fixture"

func run(t *testing.T, root string, prune bool) (int, string) {
	t.Helper()
	var out bytes.Buffer
	return sumswitch.CheckRoot(root, "sumswitch-baseline.json", prune, &out), out.String()
}

func TestSwitchesMissingAMemberFail(t *testing.T) {
	code, out := run(t, fixture, false)
	if code != 1 {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"internal/sealed/sealed.go:",
		"switch over Shape has no case for Triangle",
		"switch over Shape has no case for Square, Triangle",
		"switch over Color has no case for Blue",
		"switch over Level has no case for High",
		"4 new findings, 0 stale",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestAcceptedSwitchesAreNotReported(t *testing.T) {
	_, out := run(t, fixture, false)
	for _, function := range []string{"AllCases", "DefaultWithAll", "NestedCovers", "OpenIgnored", "AllNamed", "AliasCounts", "LoneIgnored", "TaglessIgnored"} {
		if strings.Contains(out, " "+function+":") {
			t.Errorf("%s was reported:\n%s", function, out)
		}
	}
	if strings.Contains(out, "Wrapper") || strings.Contains(out, "no case for Wrapper") {
		t.Errorf("a wrapper was demanded as a variant:\n%s", out)
	}
}

func TestADefaultDoesNotExcuseAMissingMember(t *testing.T) {
	_, out := run(t, fixture, false)
	if !strings.Contains(out, "switch over Shape has no case for Square, Triangle") || !strings.Contains(out, "switch over Level has no case for High") {
		t.Errorf("a switch with a default was excused:\n%s", out)
	}
}

func TestBaselineFindingsPassAndCountTheSwitches(t *testing.T) {
	root := copyFixture(t)
	keys := baselineKeys(t, root)
	if err := baseline.Write(filepath.Join(root, "sumswitch-baseline.json"), keys); err != nil {
		t.Fatal(err)
	}
	code, out := run(t, root, false)
	if code != 0 || !strings.Contains(out, "check:sumswitch ok: 9 switches over closed types (5 type switches, 4 value switches)") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestAStaleBaselineLineFailsUntilPruned(t *testing.T) {
	root := copyFixture(t)
	keys := append(baselineKeys(t, root), "internal/sealed/gone.go Gone: Shape lacks Round")
	path := filepath.Join(root, "sumswitch-baseline.json")
	if err := baseline.Write(path, keys); err != nil {
		t.Fatal(err)
	}
	if code, out := run(t, root, false); code != 1 || !strings.Contains(out, "gone.go Gone: Shape lacks Round: gone from the code") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if code, out := run(t, root, true); code != 0 {
		t.Fatalf("exit %d after prune: %s", code, out)
	}
}

// baselineKeys is the baseline line of each finding in the module at root.
func baselineKeys(t *testing.T, root string) []string {
	t.Helper()
	loaded, err := loadForTest(root)
	if err != nil {
		t.Fatal(err)
	}
	found, _, err := sumswitch.FindingsOf(sumswitch.NewScan(loaded), root, loaded)
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, len(found))
	for i, each := range found {
		keys[i] = each.Key
	}
	return keys
}

// copyFixture copies the fixture module to a temp directory, so a test may write a baseline into it.
func copyFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(fixture, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, _ := filepath.Rel(fixture, path)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func loadForTest(root string) ([]*packages.Package, error) {
	module, err := loader.LoadModule(root)
	return module.Shipped(), err
}
