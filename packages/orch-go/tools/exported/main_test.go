package exported_test

import (
	"bytes"
	"github.com/BryanCE/orch/packages/orch-go/tools/exported"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = "testdata/fixture"

func run(t *testing.T, baselinePath string, prune bool) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := exported.CheckRoot(fixture, baselinePath, prune, true, &out)
	return code, out.String()
}

func TestEachClassIsFound(t *testing.T) {
	code, text := run(t, filepath.Join(t.TempDir(), "baseline.json"), false)
	if code != 1 {
		t.Fatalf("exit %d, want 1 (no baseline holds the leaks):\n%s", code, text)
	}
	for _, want := range []string{
		"lib.go:5 test-only TestOnlyFunc",
		"lib.go:7 unused-outside UnusedFunc",
		"lib.go:18 unused-outside Square.Hidden",
		"lib.go:13 unused-outside Square.Raw",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q:\n%s", want, text)
		}
	}
}

func TestUsedNamesAreNotListed(t *testing.T) {
	_, text := run(t, filepath.Join(t.TempDir(), "baseline.json"), false)
	for _, unwanted := range []string{" UsedFunc", " Square.Area", " Square.Side", " Shape", " Measure", " Square\n", "Shape.Area", "box.Value", "Fixture"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("output lists %q, which another package uses:\n%s", unwanted, text)
		}
	}
	if !strings.Contains(text, "total") {
		t.Errorf("no totals row:\n%s", text)
	}
}

func TestBaselineOnlyShrinks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "baseline.json")
	if code, text := run(t, path, true); code != 0 {
		t.Fatalf("writing the baseline exited %d:\n%s", code, text)
	}
	if code, text := run(t, path, false); code != 0 {
		t.Fatalf("a matching baseline exited %d:\n%s", code, text)
	}
	if err := os.WriteFile(path, []byte(`["internal/lib 1"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, text := run(t, path, false); code != 1 || !strings.Contains(text, "internal/lib 4") {
		t.Fatalf("a rise exited %d:\n%s", code, text)
	}
	if err := os.WriteFile(path, []byte(`["internal/lib 9"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, text := run(t, path, false); code != 1 || !strings.Contains(text, "internal/lib 9") {
		t.Fatalf("a fall exited %d:\n%s", code, text)
	}
}
