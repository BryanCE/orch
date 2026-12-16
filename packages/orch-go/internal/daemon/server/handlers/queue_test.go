package handlers

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestQueueHandlersParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/queue.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, c := range calls {
		switch c.Fn {
		case "ListQueued":
			params := parity.Arg[orchd.QueueListParams](t, c, 1)
			got, err := ListQueued(context.Background(), s, params, time.UnixMilli(0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		case "CancelQueued":
			params := parity.Arg[CancelQueuedParams](t, c, 1)
			got, err := CancelQueued(context.Background(), s, params, time.UnixMilli(0))
			if err != nil {
				parity.SameError(t, c, err)
				continue
			}
			parity.Same(t, c, got)
		case "EditQueued":
			params := parity.Arg[EditQueuedParams](t, c, 1)
			got, err := EditQueued(context.Background(), s, params, time.UnixMilli(0))
			if err != nil {
				parity.SameError(t, c, err)
				continue
			}
			parity.Same(t, c, got)
		case "TakeOnQueued":
			params := parity.Arg[TakeOnQueuedParams](t, c, 1)
			got, err := TakeOnQueued(context.Background(), s, params, time.UnixMilli(0))
			if err != nil {
				parity.SameError(t, c, err)
				continue
			}
			parity.Same(t, c, got)
		case "ReapQueued":
			params := parity.Arg[ReapQueuedParams](t, c, 1)
			got, err := ReapQueued(context.Background(), s, params)
			if err != nil {
				parity.SameError(t, c, err)
				continue
			}
			parity.Same(t, c, got)
		case "IntakeQueued":
			params := parity.Arg[orchd.QueueIntakeBody](t, c, 1)
			got, err := IntakeQueued(context.Background(), s, params, time.UnixMilli(0))
			if err != nil {
				parity.SameError(t, c, err)
				continue
			}
			parity.Same(t, c, got)
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}
