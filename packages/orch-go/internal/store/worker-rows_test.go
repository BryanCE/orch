package store_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWorkerRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/worker-rows.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		if call.Fn != "isWorkerAgent" {
			t.Fatalf("unknown function %q", call.Fn)
		}
		got, err := s.IsWorkerAgent(context.Background(), parity.Arg[types.AgentId](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	goDir := t.TempDir()
	gs, err := store.Open(context.Background(), goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedParityAgents(context.Background(), t, gs, "agent-worker")
	if err := gs.SetWorker(context.Background(), "agent-worker", 10); err != nil {
		t.Fatal(err)
	}
	if err := gs.Close(); err != nil {
		t.Fatal(err)
	}
	other := parity.Calls(t, "scripts/parity/store/worker-rows.ts", goDir, "--read-only")
	compareStoreCalls(t, calls, other)
}
