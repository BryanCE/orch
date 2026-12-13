package server

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRpcParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/rpc.ts") {
		switch call.Fn {
		case "subscriberBehind":
			queued := parity.Arg[int64](t, call, 0)
			// An undefined limit is left out of the recorded arguments.
			var limit *int64
			if len(call.Args) > 1 {
				limit = parity.Arg[*int64](t, call, 1)
			}
			parity.Same(t, call, SubscriberBehind(queued, limit))
		default:
			t.Fatalf("no Go port for parity function %q", call.Fn)
		}
	}
}
