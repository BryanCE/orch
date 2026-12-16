package store_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLaneRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/lane-rows.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		switch call.Fn {
		case "laneOf":
			got, err := s.LaneOf(context.Background(), parity.Arg[types.AgentId](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	goDir := t.TempDir()
	gs, err := store.Open(context.Background(), goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedParityAgents(context.Background(), t, gs, "agent-lane")
	lane := "build"
	if err := gs.SetLane(context.Background(), "agent-lane", 10, lane); err != nil {
		t.Fatal(err)
	}
	if err := gs.Close(); err != nil {
		t.Fatal(err)
	}
	other := parity.Calls(t, "scripts/parity/store/lane-rows.ts", goDir, "--read-only")
	compareStoreCalls(t, calls, other)
}

func compareStoreCalls(t *testing.T, expected, actual []parity.Call) {
	t.Helper()
	if len(expected) != len(actual) {
		t.Fatalf("call count %d != %d", len(expected), len(actual))
	}
	for i := range expected {
		var got any
		if err := json.Unmarshal(actual[i].Result, &got); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, expected[i], got)
	}
}
