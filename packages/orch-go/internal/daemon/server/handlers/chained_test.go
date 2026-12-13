package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRefuseChainedParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/chained.ts") {
		var context types.RpcRequestContext
		switch call.Fn {
		case "refuseChained":
			context = parity.Arg[types.RpcRequestContext](t, call, 0)
			got := RefuseChained(context, parity.Arg[string](t, call, 1))
			if got != nil {
				parity.Same(t, call, got)
			} else {
				parity.Same(t, call, nil)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
