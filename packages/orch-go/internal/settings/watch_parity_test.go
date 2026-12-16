package settings_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// TestSettingsWatchParity compares deepestDirectory with the TypeScript function over a directory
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
				found := settings.DeepestDirectory(filepath.Join(root, start), filepath.Join(root, floor))
				if !found.Set {
					parity.Same(t, call, json.RawMessage("null"))
					return
				}
				relative, err := filepath.Rel(root, found.Value)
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
