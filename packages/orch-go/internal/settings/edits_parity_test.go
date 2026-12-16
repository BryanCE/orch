package settings

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
				edits, err := SettingsEdits(file, base, next)
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				parity.Same(t, call, edits)
			case "editedKey":
				parity.Same(t, call, EditedKey(testRegistry(t), parity.Arg[string](t, call, 0)))
			case "editedKeys":
				parity.Same(t, call, EditedKeys(testRegistry(t), parity.Arg[[]settingsEdit](t, call, 0)))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
