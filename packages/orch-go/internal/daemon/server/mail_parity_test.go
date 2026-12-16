package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestMailParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/mail.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "leadOf":
				id := parity.Arg[string](t, call, 0)
				got, err := server.LeadOf(ctx, db, id)
				parity.SameResult(t, call, got.Pointer(), err)
			case "peerEdge":
				from := parity.Arg[string](t, call, 0)
				target := parity.Arg[string](t, call, 1)
				got, err := server.PeerEdge(ctx, db, types.OrchSettingsFleet{CrossSpace: false}, from, target)
				parity.SameResult(t, call, got, err)
			case "readMail":
				credential := parity.Arg[orchd.Caller](t, call, 0)
				code := parity.Arg[string](t, call, 1)
				got, err := server.ReadMail(ctx, db, credential, code)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
