package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestMachineParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/machine.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	handlers := handlers.MachineHandlers(state, launch.HostFacts{Os: orchd.HostOsLinux})
	peer := orchd.HostId("host-a")
	request := types.RpcRequestContext{Peer: orchd.Some(peer)}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "notifierProbe":
				params := parity.Arg[wire.NotifierProbeParams](t, call, 0)
				got, err := handlers.NotifierProbe(ctx, params, nil, request)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
