package handlers

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
)

// The store has one connection. A write whose gate reads the store, taken while another write is
// queued, must come back: a transaction held around the gate would wait on the queued write's drain,
// and the drain on the transaction.
func TestAcceptTextWriteReturnsWhileAWriteIsQueued(t *testing.T) {
	ctx, state := servertest.IdleState(t, t.TempDir())
	db := dbOf(state)
	gate := func(string) error {
		db.QueueWrite(func(context.Context, *sql.Tx) error { return nil })
		_, err := db.SelectAgentStatus(ctx, "nobody")
		return err
	}
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		// The target does not exist, so the delivery fails: the test holds only that the call returns.
		_, _ = acceptTextWrite(ctx, state, "nobody", TextPayload{Action: "dispatch", Text: "task"}, "write-1", gate)
	}()
	select {
	case <-returned:
	case <-time.After(10 * time.Second):
		t.Fatal("acceptTextWrite did not return: a store call waits on a transaction that waits on it")
	}
}
