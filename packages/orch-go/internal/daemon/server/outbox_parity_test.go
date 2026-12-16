package server_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOutboxParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/outbox.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	send := func(string, json.RawMessage, types.DeliveryId) (types.OutboxDelivery, error) {
		return types.OutboxDeliveryAcked, nil
	}
	outbox := server.NewOutbox(state, send, func() time.Time { return time.UnixMilli(1000) }, 3, logtest.Discard{})
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "deliverOutboxMessage":
				id := parity.Arg[string](t, call, 0)
				err := outbox.Deliver(ctx, types.DeliveryId(id))
				parity.SameError(t, call, err)
			case "selectOutboxMessage":
				id := parity.Arg[string](t, call, 0)
				got, err := db.SelectOutboxMessage(ctx, types.DeliveryId(id))
				parity.SameResult(t, call, got, err)
			case "drainOutbox":
				got, err := outbox.Drain(ctx)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
