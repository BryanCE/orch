package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// checkQueueCall runs one queue handler on a recorded call's params and compares its answer, or its
// error, with the TypeScript one.
func checkQueueCall[P any, R any](t *testing.T, c parity.Call, call func(P) (R, error)) {
	t.Helper()
	got, err := call(parity.Arg[P](t, c, 1))
	if err != nil {
		parity.SameError(t, c, err)
		return
	}
	parity.Same(t, c, got)
}

// queueParityChecks runs each queue handler the parity script calls, by its name.
func queueParityChecks(ctx context.Context, s *store.Store) map[string]func(*testing.T, parity.Call) {
	epoch := time.UnixMilli(0)
	return map[string]func(*testing.T, parity.Call){
		"ListQueued": func(t *testing.T, c parity.Call) {
			got, err := handlers.ListQueued(ctx, s, parity.Arg[orchd.QueueListParams](t, c, 1), epoch)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		},
		"CancelQueued": func(t *testing.T, c parity.Call) {
			checkQueueCall(t, c, func(p handlers.CancelQueuedParams) (any, error) { return handlers.CancelQueued(ctx, s, p, epoch) })
		},
		"EditQueued": func(t *testing.T, c parity.Call) {
			checkQueueCall(t, c, func(p handlers.EditQueuedParams) (any, error) { return handlers.EditQueued(ctx, s, p, epoch) })
		},
		"TakeOnQueued": func(t *testing.T, c parity.Call) {
			checkQueueCall(t, c, func(p handlers.TakeOnQueuedParams) (any, error) { return handlers.TakeOnQueued(ctx, s, p, epoch) })
		},
		"ReapQueued": func(t *testing.T, c parity.Call) {
			checkQueueCall(t, c, func(p handlers.ReapQueuedParams) (any, error) { return handlers.ReapQueued(ctx, s, p) })
		},
		"IntakeQueued": func(t *testing.T, c parity.Call) {
			checkQueueCall(t, c, func(p orchd.QueueIntakeBody) (any, error) { return handlers.IntakeQueued(ctx, s, p, epoch) })
		},
	}
}

func TestQueueHandlersParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/queue.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	checks := queueParityChecks(context.Background(), s)
	for _, c := range calls {
		check, ok := checks[c.Fn]
		if !ok {
			t.Fatalf("unknown parity function %q", c.Fn)
		}
		check(t, c)
	}
}
