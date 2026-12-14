package settings

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// TestSettingsWatchParity compares DeepestDirectory with the TypeScript function over a directory
// that holds a/b, with the paths given relative to it.
func TestSettingsWatchParity(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a", "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, call := range parity.Calls(t, "scripts/parity/settings/watch.ts", root) {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "DeepestDirectory":
				start := parity.Arg[string](t, call, 0)
				floor := parity.Arg[string](t, call, 1)
				found := DeepestDirectory(filepath.Join(root, start), filepath.Join(root, floor))
				if found == nil {
					parity.Same(t, call, nil)
					return
				}
				relative, err := filepath.Rel(root, *found)
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, relative)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
