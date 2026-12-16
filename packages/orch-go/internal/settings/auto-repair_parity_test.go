package settings_test

import (
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestAutomaticSettingsRepairParity writes each recorded settings text to a file, runs the Go
// automatic repair on it and compares what it would change and the file it leaves.
func TestAutomaticSettingsRepairParity(t *testing.T) {
	given := t.TempDir()
	work := filepath.Join(given, "go")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(work, "settings.json")
	for _, call := range parity.Calls(t, "scripts/parity/settings/auto-repair.ts", given) {
		t.Run(call.Fn, func(t *testing.T) {
			text := parity.Arg[*string](t, call, 0)
			if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if text != nil {
				if err := os.WriteFile(file, []byte(*text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			reg := settings.TestRegistry(t)
			manager := settings.FileSettingsManager(reg, types.OrchDir(work))
			repair, err := settings.AutomaticSettingsRepair(reg, manager)
			if err != nil {
				parity.SameError(t, call, errors.New(strings.ReplaceAll(err.Error(), work, "<dir>")))
				return
			}
			if repair == nil {
				parity.Same(t, call, json.RawMessage("null"))
				return
			}
			if err := repair.Apply(); err != nil {
				parity.SameError(t, call, errors.New(strings.ReplaceAll(err.Error(), work, "<dir>")))
				return
			}
			parity.Same(t, call, map[string]any{"changes": repair.Changes, "after": writtenJSON(t, manager)})
		})
	}
}

// writtenJSON is the JSON the manager's file holds after a repair, or nil when no file is written.
func writtenJSON(t *testing.T, manager types.SettingsManager) any {
	t.Helper()
	written, err := manager.Text()
	if err != nil {
		t.Fatal(err)
	}
	var after any
	if written.Set {
		if err := json.Unmarshal([]byte(written.Value), &after); err != nil {
			t.Fatalf("repaired text is not JSON: %v", err)
		}
	}
	return after
}
