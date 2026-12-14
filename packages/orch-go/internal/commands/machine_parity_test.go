package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTimeoutMsParity(t *testing.T) {
	services := types.DaemonClient{Settings: panickingSettings{}}
	for _, call := range parity.Calls(t, "scripts/parity/commands/machine.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			if call.Fn != "timeoutMs" {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			key := parity.Arg[string](t, call, 1)
			parity.Same(t, call, TimeoutMs(services, key))
		})
	}
}
