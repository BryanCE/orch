package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSettingsEditsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/edits.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "settingsEdits":
				file := parity.Arg[string](t, call, 0)
				base := parity.Arg[orchd.Optional[string]](t, call, 1)
				next := parity.Arg[string](t, call, 2)
				edits, err := settings.SettingsEdits(file, base, next)
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				parity.Same(t, call, edits)
			case "editedKey":
				parity.Same(t, call, settings.EditedKey(settings.TestRegistry(t), parity.Arg[string](t, call, 0)))
			case "editedKeys":
				parity.Same(t, call, settings.EditedKeys(settings.TestRegistry(t), parity.Arg[[]settings.SettingsEdit](t, call, 0)))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
