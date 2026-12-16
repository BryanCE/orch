package entities_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCloseTargetOfAgentParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/close-targets.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			if call.Fn != "closeTargetOfAgent" {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			agent := parity.Arg[types.HereAgent](t, call, 0)
			got, err := entities.CloseTargetOfAgent(ctx, state.Backends, state.Store.Get(), state.Presence, agent, func(string, orchd.Optional[string]) {})
			parity.SameResult(t, call, got, err)
		})
	}
}
