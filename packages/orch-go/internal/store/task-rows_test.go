package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTaskRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/task-rows.ts", dir)
	s, err := Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareTaskCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	goDir := t.TempDir()
	gs, err := Open(context.Background(), goDir, time.Second)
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

func seedTaskRows(t *testing.T, s *Store) {
	t.Helper()
	ctx := context.Background()
	seedParityAgents(ctx, t, s, "lead", "worker", "gone", "pack-a")
	if err := s.InsertSpace(ctx, "space-a", "space-a", "", 1); err != nil {
		t.Fatal(err)
	}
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
	if err := s.InsertAttempt(ctx, "task-space", "worker", "dispatch-a", 40); err != nil {
		t.Fatal(err)
	}
	result := json.RawMessage(`{"ok":true}`)
	if err := s.SettleAttempt(ctx, "task-space", 40, 50, types.TaskAttemptOutcomeDone, AttemptSettlement{Result: result}); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertCancellation(ctx, "task-pack", "lead", 60); err != nil {
		t.Fatal(err)
	}
	if err := s.OpenIntake(ctx, "pack-a", "space-a", 5); err != nil {
		t.Fatal(err)
	}
	text := "updated"
	if err := s.UpdateTask(ctx, "task-remove", "lead", TaskChanges{Text: orchd.Some(text), Opts: json.RawMessage(`["x"]`)}); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertAttempt(ctx, "task-remove", "gone", "dispatch-b", 70); err != nil {
		t.Fatal(err)
	}
	errorText := "failed"
	if err := s.SettleAttempt(ctx, "task-remove", 70, 80, types.TaskAttemptOutcomeFailed, AttemptSettlement{Error: orchd.Some(errorText)}); err != nil {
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

func compareTaskCalls(t *testing.T, s *Store, calls []parity.Call) {
	t.Helper()
	ctx := context.Background()
	for _, call := range calls {
		switch call.Fn {
		case "taskState":
			got, err := s.TaskState(ctx, parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "taskById":
			got, err := s.TaskByID(ctx, parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "agentsInTaskScope":
			got, err := s.AgentsInTaskScope(ctx, parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "allTasks":
			got, err := s.AllTasks(ctx)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "attemptsOf":
			got, err := s.AttemptsOf(ctx, parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "openTasksInScope":
			got, err := s.OpenTasksInScope(ctx, parity.Arg[types.ScopeQuery](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "intakesOf":
			got, err := s.IntakesOf(ctx, parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
