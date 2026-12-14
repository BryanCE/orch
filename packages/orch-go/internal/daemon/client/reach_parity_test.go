package client

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReachParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/reach.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "starvedDaemonRefusal":
				directory := parity.Arg[types.OrchDir](t, call, 0)
				lockPid := parity.Arg[*int64](t, call, 1)
				silence := parity.Arg[daemonSilence](t, call, 2)
				parity.Same(t, call, StarvedDaemonRefusal(directory, lockPid, silence))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
