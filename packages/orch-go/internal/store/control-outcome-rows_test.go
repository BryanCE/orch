package store_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const controlOutcomeRowsParityScript = "scripts/parity/store/control-outcome-rows.ts"

func TestControlOutcomeRowsParity(t *testing.T) {
	ctx := t.Context()
	calls := parity.Calls(t, controlOutcomeRowsParityScript, t.TempDir())

	// The script deletes as it records, so the Go side seeds the same rows and
	// makes the same deletes in order.
	s := seedControlOutcomes(t, t.TempDir())
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, call := range calls {
		if call.Fn != "deleteControlOutcomesBefore" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		got, err := s.DeleteControlOutcomesBefore(ctx, parity.Arg[int64](t, call, 0))
		sameOrError(t, call, got, err)
	}

	fresh := t.TempDir()
	written := seedControlOutcomes(t, fresh)
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	requireParityCalls(t, calls, parity.Calls(t, controlOutcomeRowsParityScript, fresh, "--read-only"))
}

func seedControlOutcomes(t *testing.T, dir string) *store.Store {
	t.Helper()
	ctx := t.Context()
	written, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := written.EnsureHarness(ctx, "pi", "pi", int64Ptr(1)); err != nil {
		t.Fatal(err)
	}
	_, err = written.InsertAgent(ctx, types.AgentInput{ID: "agent-a", HarnessID: "pi", Host: testHostIdentity(), Cwd: "/tmp", Name: "agent-a", CreatedAt: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := written.InsertControlOutcome(ctx, types.ControlOutcomeRecord{ID: "outcome-a", AgentID: "agent-a", Command: "focus", Requested: json.RawMessage(`{"pane":"one"}`), SettledAt: 10}); err != nil {
		t.Fatal(err)
	}
	failure := "failed"
	if err := written.InsertControlOutcome(ctx, types.ControlOutcomeRecord{ID: "outcome-b", AgentID: "agent-a", Command: "focus", Requested: json.RawMessage(`{"pane":"two"}`), SettledAt: 20, Error: failure}); err != nil {
		t.Fatal(err)
	}
	return written
}
