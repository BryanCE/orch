package store_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTaskRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/task-rows.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareTaskCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	goDir := t.TempDir()
	gs, err := store.Open(context.Background(), goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedTaskRows(t, gs)
	if err := gs.Close(); err != nil {
		t.Fatal(err)
	}
	other := parity.Calls(t, "scripts/parity/store/task-rows.ts", goDir, "--read-only")
	compareStoreCalls(t, calls, other)
}

func seedTaskRows(t *testing.T, s *store.Store) {
	t.Helper()
	ctx := context.Background()
	seedParityAgents(ctx, t, s, "lead", "worker", "gone", "pack-a")
	if err := s.InsertSpace(ctx, "space-a", "space-a", "", 1); err != nil {
		t.Fatal(err)
	}
	enqueueParityTasks(ctx, t, s)
	recordParityHistory(ctx, t, s)
	changeParityTasks(ctx, t, s)
}

// enqueueParityTasks enqueues the three seeded tasks, each with its own scope.
func enqueueParityTasks(ctx context.Context, t *testing.T, s *store.Store) {
	t.Helper()
	ten, twenty, thirty := int64(10), int64(20), int64(30)
	for _, task := range []types.NewTask{
		{Id: "task-space", Text: "space task", Opts: json.RawMessage(`{"priority":1}`), EnqueuedBy: "lead", TaskScope: types.TaskScope{ScopeSpaceId: orchd.Some("space-a")}, CreatedAt: ten},
		{Id: "task-pack", Text: "pack task", Opts: json.RawMessage("null"), EnqueuedBy: "lead", TaskScope: types.TaskScope{ScopePackId: orchd.Some("pack-a")}, CreatedAt: twenty},
		{Id: "task-remove", Text: "remove", Opts: json.RawMessage("{}"), EnqueuedBy: "lead", TaskScope: types.TaskScope{ScopeSpaceId: orchd.Some("space-a")}, CreatedAt: thirty},
	} {
		if err := s.EnqueueTask(ctx, task); err != nil {
			t.Fatal(err)
		}
	}
}

// recordParityHistory records the attempts, cancellation and intake the seeded tasks need.
func recordParityHistory(ctx context.Context, t *testing.T, s *store.Store) {
	t.Helper()
	if err := s.InsertAttempt(ctx, "task-space", "worker", "dispatch-a", 40); err != nil {
		t.Fatal(err)
	}
	result := json.RawMessage(`{"ok":true}`)
	if err := s.SettleAttempt(ctx, "task-space", 40, 50, types.TaskAttemptOutcomeDone, store.AttemptSettlement{Result: result}); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertCancellation(ctx, "task-pack", "lead", 60); err != nil {
		t.Fatal(err)
	}
	if err := s.OpenIntake(ctx, "pack-a", "space-a", 5); err != nil {
		t.Fatal(err)
	}
}

// changeParityTasks updates, rescopes and deletes the seeded tasks.
func changeParityTasks(ctx context.Context, t *testing.T, s *store.Store) {
	t.Helper()
	text := "updated"
	changes := store.TaskChanges{Text: orchd.Some(text)}
	store.SetOpts(&changes, json.RawMessage(`["x"]`))
	if err := s.UpdateTask(ctx, "task-remove", "lead", changes); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertAttempt(ctx, "task-remove", "gone", "dispatch-b", 70); err != nil {
		t.Fatal(err)
	}
	errorText := "failed"
	if err := s.SettleAttempt(ctx, "task-remove", 70, 80, types.TaskAttemptOutcomeFailed, store.AttemptSettlement{Error: orchd.Some(errorText)}); err != nil {
		t.Fatal(err)
	}
	if err := s.EndAgent(ctx, "pack-a", 75, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.RescopeTask(ctx, "task-remove", "pack-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteSettledTasksBefore(ctx, 25); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSettledTasksOf(ctx, "nobody"); err != nil {
		t.Fatal(err)
	}
}

// compareParityCall runs one store read and compares its result with the recorded call.
func compareParityCall[T any](t *testing.T, call parity.Call, run func() (T, error)) {
	t.Helper()
	got, err := run()
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, call, got)
}

func compareTaskCalls(t *testing.T, s *store.Store, calls []parity.Call) {
	t.Helper()
	ctx := context.Background()
	for _, call := range calls {
		switch call.Fn {
		case "taskState":
			compareParityCall(t, call, func() (*types.TaskState, error) {
				return s.TaskState(ctx, parity.Arg[types.TaskId](t, call, 0))
			})
		case "taskById":
			compareParityCall(t, call, func() (*types.TaskRow, error) {
				return s.TaskByID(ctx, parity.Arg[types.TaskId](t, call, 0))
			})
		case "agentsInTaskScope":
			compareParityCall(t, call, func() ([]string, error) {
				return s.AgentsInTaskScope(ctx, parity.Arg[types.TaskId](t, call, 0))
			})
		case "allTasks":
			compareParityCall(t, call, func() ([]store.TaskWithState, error) {
				return s.AllTasks(ctx)
			})
		case "attemptsOf":
			compareParityCall(t, call, func() ([]store.TaskAttemptRow, error) {
				return s.AttemptsOf(ctx, parity.Arg[types.TaskId](t, call, 0))
			})
		case "openTasksInScope":
			compareParityCall(t, call, func() ([]types.TaskRow, error) {
				return s.OpenTasksInScope(ctx, parity.Arg[types.ScopeQuery](t, call, 0))
			})
		case "intakesOf":
			compareParityCall(t, call, func() ([]orchd.PackIntake, error) {
				return s.IntakesOf(ctx, parity.Arg[types.PackId](t, call, 0))
			})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
