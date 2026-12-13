package backends

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestBackendParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/backend.ts") {
		switch call.Fn {
		case "homeLabel":
			parity.Same(t, call, HomeLabel(parity.Arg[HomeSubject](t, call, 0), parity.Arg[*string](t, call, 1)))
		case "launchProgram":
			var opts BackendSpawnOpts = parity.Arg[BackendSpawnOpts](t, call, 1)
			adapter := parity.Arg[AgentLaunch](t, call, 0)
			adapter.InteractiveArgv = adapter.LaunchArgv
			got, err := LaunchProgram(adapter, opts)
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
