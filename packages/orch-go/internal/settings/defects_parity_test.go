package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSettingsDefectsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/defects.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "settingsDefectsIn":
				text := parity.Arg[orchd.Optional[string]](t, call, 0)
				defects, err := settings.SettingsDefectsIn(settings.TestRegistry(t), text)
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, defects)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
