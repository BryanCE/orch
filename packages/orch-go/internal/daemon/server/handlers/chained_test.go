package handlers_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordedContext is the part of a request context the script records; its screens hold only functions, which
// do not serialize.
type recordedContext struct {
	Transport string                       `json:"transport"`
	Peer      orchd.Optional[orchd.HostId] `json:"peer"`
}

func TestRefuseChainedParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/chained.ts") {
		switch call.Fn {
		case "refuseChained":
			recorded := parity.Arg[recordedContext](t, call, 0)
			context := types.RpcRequestContext{Transport: recorded.Transport, Peer: recorded.Peer}
			got := handlers.RefuseChained(context, parity.Arg[string](t, call, 1))
			if got != nil {
				parity.SameError(t, call, got)
			} else {
				parity.Same(t, call, json.RawMessage("null"))
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
