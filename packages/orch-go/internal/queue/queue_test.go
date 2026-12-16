package queue_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// queueParityCase runs one recorded parity call against the queue store.
type queueParityCase func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call)

// queueParityCases maps each recorded parity function name to the queue call it checks.
func queueParityCases() map[string]queueParityCase {
	return map[string]queueParityCase{
		"requireTask": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.RequireTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0))
			parity.SameError(t, call, err)
		},
		"packIntakes": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			got, err := queue.PackIntakes(ctx, s, types.PackId(parity.Arg[string](t, call, 0)))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		},
		"openPackIntake": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.OpenPackIntake(ctx, s, time.UnixMilli(10), "pack", "space", "missing")
			parity.SameError(t, call, err)
		},
		"closePackIntake": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.ClosePackIntake(ctx, s, time.UnixMilli(10), "pack", "space", "missing")
			parity.SameError(t, call, err)
		},
		"addTasks": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.AddTasks(ctx, s, time.UnixMilli(0), []string{"text"}, orchd.TaskOptions{}, "missing", types.TaskScopeSelection{})
			parity.SameError(t, call, err)
		},
		"listTasks": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			got, err := queue.ListTasks(ctx, s, time.UnixMilli(0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		},
		"history": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			got, err := queue.History(ctx, s, time.UnixMilli(0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		},
		"cancelTask": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.CancelTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), false)
			parity.SameError(t, call, err)
		},
		"editTask": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.EditTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), store.TaskChanges{})
			parity.SameError(t, call, err)
		},
		"takeOnTask": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.TakeOnTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), types.AgentId(parity.Arg[string](t, call, 1)))
			parity.SameError(t, call, err)
		},
		"reapTask": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			got, err := queue.ReapTask(ctx, s, parity.Arg[string](t, call, 0))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		},
		"claimTask": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.ClaimTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), types.AgentId(parity.Arg[string](t, call, 1)), types.DispatchId(parity.Arg[string](t, call, 2)))
			parity.SameError(t, call, err)
		},
		"nextQueuedTask": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			got, err := queue.NextQueuedTask(ctx, s, time.UnixMilli(0), types.AgentId(parity.Arg[string](t, call, 0)), parity.Arg[int](t, call, 1))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		},
		"recordTaskDone": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.RecordTaskDone(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0))
			parity.SameError(t, call, err)
		},
		"recordTaskFailure": func(ctx context.Context, t *testing.T, s *store.Store, call parity.Call) {
			_, err := queue.RecordTaskFailure(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			parity.SameError(t, call, err)
		},
	}
}

func TestQueueParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/queue.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx := context.Background()
	cases := queueParityCases()
	for _, call := range calls {
		run, ok := cases[call.Fn]
		if !ok {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		run(ctx, t, s, call)
	}
}

func TestStaleTaskAge(t *testing.T) {
	if queue.StaleTaskAgeMs != int64(24*time.Hour/time.Millisecond) {
		t.Fatalf("stale age = %d", queue.StaleTaskAgeMs)
	}
}
