package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGovernanceParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/governance.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	handler := server.Governed(state, func(_ context.Context, params json.RawMessage, _ types.RpcEventEmitter, _ types.RpcRequestContext) (json.RawMessage, error) {
		return params, nil
	})
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "stampGovernance":
				params := parity.Arg[json.RawMessage](t, call, 0)
				got, err := handler(ctx, params, nil, types.RpcRequestContext{})
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
