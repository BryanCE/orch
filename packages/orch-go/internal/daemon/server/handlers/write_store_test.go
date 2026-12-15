package handlers

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// The store has one connection. A write whose gate reads and writes the store with the unit's context,
// while another write is queued, must come back: the gate joins the unit, so it never waits on it.
func TestAcceptTextWriteReturnsWhileAWriteIsQueued(t *testing.T) {
	ctx, state := servertest.IdleState(t, t.TempDir())
	db := dbOf(state)
	gate := func(ctx context.Context, _ string) error {
		if err := db.InsertOutboxMessage(ctx, types.OutboxMessageInput{ID: "queued", Target: "nobody", Payload: types.AbortPayload{}}); err != nil {
			return err
		}
		_, err := db.SelectAgentStatus(ctx, "nobody")
		return err
	}
	returned := make(chan error, 1)
	go func() {
		// The target does not exist, so the delivery fails: the test holds only that the call returns.
		_, err := acceptTextWrite(ctx, state, "nobody", types.DispatchPayload{Text: "task"}, "write-1", gate)
		returned <- err
	}()
	select {
	case err := <-returned:
		if err != nil {
			t.Fatalf("acceptTextWrite returned: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("acceptTextWrite did not return: a store call waits on a transaction that waits on it")
	}
}
