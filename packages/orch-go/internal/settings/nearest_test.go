package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestNearestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/nearest.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "nearestKeys":
				needle := parity.Arg[string](t, call, 0)
				candidates := parity.Arg[[]string](t, call, 1)
				limit := parity.Arg[int](t, call, 2)
				parity.Same(t, call, settings.NearestKeys(needle, candidates, limit))
			case "misspelledKey":
				needle := parity.Arg[string](t, call, 0)
				candidates := parity.Arg[[]string](t, call, 1)
				maxEdits := parity.Arg[int](t, call, 2)
				parity.Same(t, call, settings.MisspelledKey(needle, candidates, maxEdits))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
