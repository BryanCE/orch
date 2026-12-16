package dispatch_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTargetResolutionParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/control-dispatch.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "resolveTargetAdapter":
				agent := parity.Arg[string](t, call, 0)
				got, err := dispatch.ResolveTargetAdapter(ctx, state.Store.Get(), state.Presence, state.PackageRoot(), types.AgentId(agent))
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				if got == nil {
					parity.Same(t, call, json.RawMessage("null"))
					return
				}
				parity.Same(t, call, got.Id)
			case "resolveTargetRoute":
				agent := parity.Arg[types.HereAgent](t, call, 0)
				got, err := dispatch.ResolveTargetRoute(ctx, state.Backends, state.Store.Get(), agent)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
