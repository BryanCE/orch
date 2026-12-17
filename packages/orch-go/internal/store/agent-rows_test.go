package store_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestAgentRowsParity runs both directions. First, the script seeds a store and records what every reader returns
// and what each refused write returns; the Go functions, run on that store, must return the same. Second, a fresh
// store gets the same writes from Go, and the script's read-only run over it must record the same calls.

// checkAgentRowsCall runs the Go reader or writer that one recorded call names, and compares its result with the call.

// checkAgentLookup runs a recorded read of one agent or of a set of agents, and reports whether it named one.

// The machine's own identity. The second direction takes it from this call and writes it itself.

// checkAgentHostLookup runs a recorded read by host, process or identity, and reports whether it named one.

// checkAgentWrite runs a recorded writer of agent rows, and reports whether it named one.

// replayAgentRowsOverGo writes the seed through the Go writers into a fresh store, and checks that the script's
// read-only run over that store records the same calls.

// seedAgentRows writes the rows the script's seed writes, in the same order, with the same ids and times, through
// the Go writers. The session registrations mint their ids here, so the script never prints one: each session is
// ended before the readers run.

// agentRowsFar is the host the script's remote agent and session run on.

func TestEndingAnAgentClosesItsOpenQuestion(t *testing.T) {
	ctx := t.Context()
	s, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close(t.Context()) })
	version := int64(1)
	host := orchd.HostIdentity{Id: "here", Name: "here", Os: orchd.HostOsLinux}
	steps := []func() error{
		func() error { return s.EnsureHarness(ctx, "pi", "pi", &version) },
		func() error {
			_, err := s.InsertAgent(ctx, types.AgentInput{ID: "asker", HarnessID: "pi", Host: host, Cwd: "/work", Name: "asker", CreatedAt: 1})
			return err
		},
		func() error {
			return s.RecordQuestion(ctx, store.QuestionInput{ID: "q-open", AgentID: "asker", Question: "Continue?", AskedAt: 2}, false)
		},
		func() error { return s.EndAgent(ctx, "asker", 3, "") },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	pending, err := s.PendingQuestions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Errorf("an ended agent still asks: %+v", pending)
	}
}
