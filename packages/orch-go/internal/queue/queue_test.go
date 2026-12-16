package queue

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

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
	for _, call := range calls {
		switch call.Fn {
		case "requireTask":
			_, err := RequireTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0))
			parity.SameError(t, call, err)
		case "packIntakes":
			got, err := PackIntakes(ctx, s, parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "openPackIntake":
			_, err := OpenPackIntake(ctx, s, time.UnixMilli(10), "pack", "space", "missing")
			parity.SameError(t, call, err)
		case "closePackIntake":
			_, err := ClosePackIntake(ctx, s, time.UnixMilli(10), "pack", "space", "missing")
			parity.SameError(t, call, err)
		case "addTasks":
			_, err := AddTasks(ctx, s, time.UnixMilli(0), []string{"text"}, orchd.TaskOptions{}, "missing", types.TaskScopeSelection{})
			parity.SameError(t, call, err)
		case "listTasks":
			got, err := ListTasks(ctx, s, time.UnixMilli(0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "history":
			got, err := History(ctx, s, time.UnixMilli(0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "cancelTask":
			_, err := CancelTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), false)
			parity.SameError(t, call, err)
		case "editTask":
			_, err := EditTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), store.TaskChanges{})
			parity.SameError(t, call, err)
		case "takeOnTask":
			_, err := TakeOnTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			parity.SameError(t, call, err)
		case "reapTask":
			got, err := ReapTask(ctx, s, parity.Arg[string](t, call, 0))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "claimTask":
			_, err := ClaimTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2))
			parity.SameError(t, call, err)
		case "nextQueuedTask":
			got, err := NextQueuedTask(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "recordTaskDone":
			_, err := RecordTaskDone(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0))
			parity.SameError(t, call, err)
		case "recordTaskFailure":
			_, err := RecordTaskFailure(ctx, s, time.UnixMilli(0), parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			parity.SameError(t, call, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestStaleTaskAge(t *testing.T) {
	if stale_task_age_ms != int64(24*time.Hour/time.Millisecond) {
		t.Fatalf("stale age = %d", stale_task_age_ms)
	}
}
