package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStartupParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/startup.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "startupSignal":
				startup := orchd.HarnessTraitsStartup(parity.Arg[string](t, call, 0))
				row := parity.Arg[orchd.StatusRow](t, call, 1)
				check := StartupSignal(&startup)
				parity.Same(t, call, check != nil && check(row))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
