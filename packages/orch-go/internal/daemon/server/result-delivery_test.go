package server

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTaskResultBody(t *testing.T) {
	done := types.TaskAttemptOutcomeDone
	got, err := taskResultBody("worker", "task text", types.AttemptRow{Outcome: &done, Result: json.RawMessage(`{"answer":42}`)})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[result from worker] task text\n{\"answer\":42}"; got != want {
		t.Fatalf("done result = %q, want %q", got, want)
	}
	failed := types.TaskAttemptOutcomeFailed
	got, err = taskResultBody("worker", "task text", types.AttemptRow{Outcome: &failed})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[failed on worker] task text\nno error recorded"; got != want {
		t.Fatalf("failure result = %q, want %q", got, want)
	}
	errorText := "failed for a reason"
	got, err = taskResultBody("worker", "task text", types.AttemptRow{Outcome: &failed, Error: &errorText})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[failed on worker] task text\nfailed for a reason"; got != want {
		t.Fatalf("failure with error = %q, want %q", got, want)
	}
}
