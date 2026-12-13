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
	defer s.Close()
	ctx := context.Background()
	for _, call := range calls {
		switch call.Fn {
		case "requireTask":
			_, err := RequireTask(ctx, s, parity.Arg[string](t, call, 0))
			parity.Same(t, call, err)
		case "packIntakes":
			got, err := PackIntakes(ctx, s, parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "openPackIntake":
			_, err := OpenPackIntake(ctx, s, "pack", "space", "missing", 10)
			parity.Same(t, call, err)
		case "closePackIntake":
			_, err := ClosePackIntake(ctx, s, "pack", "space", "missing", 10)
			parity.Same(t, call, err)
		case "addTask":
			_, err := AddTask(ctx, s, "text", orchd.TaskOptions{}, "missing", types.TaskScopeSelection{})
			parity.Same(t, call, err)
		case "addTasks":
			_, err := AddTasks(ctx, s, []string{"text"}, orchd.TaskOptions{}, "missing", types.TaskScopeSelection{})
			parity.Same(t, call, err)
		case "listTasks":
			got, err := ListTasks(ctx, s)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "history":
			got, err := History(ctx, s)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "cancelTask":
			_, err := CancelTask(ctx, s, parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), false)
			parity.Same(t, call, err)
		case "editTask":
			_, err := EditTask(ctx, s, parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), store.TaskChanges{})
			parity.Same(t, call, err)
		case "takeOnTask":
			_, err := TakeOnTask(ctx, s, parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			parity.Same(t, call, err)
		case "reapTask":
			got, err := ReapTask(ctx, s, parity.Arg[string](t, call, 0))
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "claimTask":
			_, err := ClaimTask(ctx, s, parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2))
			parity.Same(t, call, err)
		case "nextQueuedTask":
			got, err := NextQueuedTask(ctx, s, parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "taskShouldRetry":
			task := parity.Arg[orchd.Task](t, call, 0)
			maxRetries := parity.Arg[int](t, call, 1)
			parity.Same(t, call, TaskShouldRetry(task, maxRetries))
		case "recordTaskDone":
			_, err := RecordTaskDone(ctx, s, parity.Arg[string](t, call, 0))
			parity.Same(t, call, err)
		case "recordTaskFailure":
			_, err := RecordTaskFailure(ctx, s, parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			parity.Same(t, call, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestStaleTaskAge(t *testing.T) {
	if STALE_TASK_AGE_MS != int64(24*time.Hour/time.Millisecond) {
		t.Fatalf("stale age = %d", STALE_TASK_AGE_MS)
	}
}
