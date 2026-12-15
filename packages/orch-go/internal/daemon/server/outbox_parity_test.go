package server_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOutboxParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/outbox.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	deps := types.OutboxDeps{
		Deliver: func(string, json.RawMessage, string) (types.OutboxDelivery, error) {
			return types.OutboxDeliveryAcked, nil
		},
		Now:         func() time.Time { return time.UnixMilli(1000) },
		MaxAttempts: 3,
	}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "deliverOutboxMessage":
				id := parity.Arg[string](t, call, 0)
				err := server.DeliverOutboxMessage(ctx, state, id, deps)
				parity.SameResult(t, call, nil, err)
			case "selectOutboxMessage":
				id := parity.Arg[string](t, call, 0)
				got, err := db.SelectOutboxMessage(ctx, id)
				parity.SameResult(t, call, got, err)
			case "drainOutbox":
				got, err := server.DrainOutbox(ctx, state, deps)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
