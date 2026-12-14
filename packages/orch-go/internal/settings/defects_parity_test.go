package settings

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSettingsDefectsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/defects.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "settingsDefectsIn":
				text := parity.Arg[*string](t, call, 0)
				parity.Same(t, call, SettingsDefectsIn(text))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
