package server_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestTaskResultBody(t *testing.T) {
	done := orchd.TaskAttemptOutcomeDone
	var answer orchd.JsonValue
	if err := json.Unmarshal([]byte(`{"answer":42}`), &answer); err != nil {
		t.Fatal(err)
	}
	got, err := server.TaskResultBody("worker", "task text", orchd.TaskAttempt{Outcome: orchd.Some(done), Result: &answer})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[result from worker] task text\n{\"answer\":42}"; got != want {
		t.Fatalf("done result = %q, want %q", got, want)
	}
	failed := orchd.TaskAttemptOutcomeFailed
	got, err = server.TaskResultBody("worker", "task text", orchd.TaskAttempt{Outcome: orchd.Some(failed)})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[failed on worker] task text\nno error recorded"; got != want {
		t.Fatalf("failure result = %q, want %q", got, want)
	}
	errorText := "failed for a reason"
	got, err = server.TaskResultBody("worker", "task text", orchd.TaskAttempt{Outcome: orchd.Some(failed), Error: orchd.Some(errorText)})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[failed on worker] task text\nfailed for a reason"; got != want {
		t.Fatalf("failure with error = %q, want %q", got, want)
	}
}
