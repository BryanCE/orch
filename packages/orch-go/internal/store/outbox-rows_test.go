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

func TestOutboxRowsParity(t *testing.T) {
	seedDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/outbox-rows.ts", seedDir)
	s, err := store.Open(context.Background(), seedDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareOutboxCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	goStore, err := store.Open(context.Background(), goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedOutbox(t, goStore)
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}
	goCalls := parity.Calls(t, "scripts/parity/store/outbox-rows.ts", goDir, "--read-only")
	if len(calls) != len(goCalls) {
		t.Fatalf("call count %d != %d", len(calls), len(goCalls))
	}
	for i := range calls {
		var result any
		if err := json.Unmarshal(goCalls[i].Result, &result); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, calls[i], result)
	}
}

func seedOutbox(t *testing.T, s *store.Store) {
	t.Helper()
	ctx := context.Background()
	created10, created20, created30, created50 := 10.0, 20.0, 30.0, 50.0
	for _, message := range []types.OutboxMessageInput{
		{ID: "out-a", Target: "agent-a", Payload: types.DispatchPayload{Text: "first"}, CreatedAt: created10},
		{ID: "out-b", Target: "agent-a", Payload: types.ModelPayload{Model: "m"}, CreatedAt: created20},
		{ID: "pre-hé", Target: "agent-b", Payload: types.AbortPayload{}, CreatedAt: created30},
	} {
		if err := s.InsertOutboxMessage(ctx, message); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.MarkOutboxAwaiting(ctx, "out-b"); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkOutboxDelivered(ctx, "pre-hé"); err != nil {
		t.Fatal(err)
	}
	if err := s.BumpOutboxAttempt(ctx, "out-a", 40); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertOutboxMessage(ctx, types.OutboxMessageInput{ID: "out-c", Target: "agent-c", Payload: types.AbortPayload{}, CreatedAt: created50}); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkOutboxUndeliverable(ctx, "out-c"); err != nil {
		t.Fatal(err)
	}
}

func compareOutboxCalls(t *testing.T, s *store.Store, calls []parity.Call) {
	t.Helper()
	for _, call := range calls {
		switch call.Fn {
		case "outboxMessageState", "outboxMessageUnsent", "outboxMessageOpen":
			compareOutboxStateCall(t, s, call)
		default:
			compareOutboxSelectCall(t, s, call)
		}
	}
}

// compareOutboxSelectCall runs a recorded outbox selector and checks the rows it returned.
func compareOutboxSelectCall(t *testing.T, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "selectPendingOutbox":
		got, err := s.SelectPendingOutbox(context.Background(), parity.Arg[float64](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "selectOpenOutboxForTarget":
		got, err := s.SelectOpenOutboxForTarget(context.Background(), parity.Arg[string](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "selectOutboxByIdPrefix":
		got, err := s.SelectOutboxByIDPrefix(context.Background(), parity.Arg[string](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "selectOpenOutboxTargets":
		got, err := s.SelectOpenOutboxTargets(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "selectOutboxMessage":
		got, err := s.SelectOutboxMessage(context.Background(), parity.Arg[types.DeliveryId](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

// compareOutboxStateCall runs a recorded outbox state check and compares what it returned.
func compareOutboxStateCall(t *testing.T, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "outboxMessageState":
		got, err := s.OutboxMessageState(context.Background(), parity.Arg[string](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "outboxMessageUnsent":
		got, err := s.OutboxMessageUnsent(context.Background(), parity.Arg[types.DeliveryId](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "outboxMessageOpen":
		got, err := s.OutboxMessageOpen(context.Background(), parity.Arg[types.DeliveryId](t, call, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	}
}
