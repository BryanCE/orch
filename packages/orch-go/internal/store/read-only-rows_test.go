package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const readOnlyRowsParityScript = "scripts/parity/store/read-only-rows.ts"

func TestReadOnlyRowsParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, readOnlyRowsParityScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		if call.Fn != "readOnlyOf" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		got, err := s.ReadOnlyOf(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, got, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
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
	if err := written.SetReadOnly(ctx, "agent-a", 10, policy.ReadOnly{Out: orchd.Some("/tmp/output")}); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	requireParityCalls(t, calls, parity.Calls(t, readOnlyRowsParityScript, fresh, "--read-only"))
}
