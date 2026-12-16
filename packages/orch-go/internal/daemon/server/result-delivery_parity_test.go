package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDeliverTaskResultParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/result-delivery.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "deliverTaskResult":
				taskID := types.TaskId(parity.Arg[string](t, call, 2))
				err := server.DeliverTaskResult(ctx, state.Wake, state.Store.Get(), nil, taskID, state.Clock(), nil)
				parity.SameError(t, call, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
