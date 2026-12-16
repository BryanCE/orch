package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCoversAgentParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/role-cover.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "coversAgent":
				appliesTo := parity.Arg[[]types.Role](t, call, 0)
				agent := parity.Arg[string](t, call, 1)
				got, err := handlers.CoversAgent(ctx, db, appliesTo, types.AgentId(agent))
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
