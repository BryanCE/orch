package table_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func tableTestState(t *testing.T) (context.Context, *server.DaemonState) {
	t.Helper()
	return servertest.IdleState(t, t.TempDir())
}

func TestWakingWakesTheWorkLoopAfterTheHandlerRan(t *testing.T) {
	ctx, state := tableTestState(t)
	ran := false
	wrapped := table.Waking(state, func(context.Context, int) (int, error) {
		ran = true
		return 7, nil
	})
	got, err := wrapped(ctx, 1)
	if err != nil || got != 7 || !ran {
		t.Fatalf("Waking = %d, %v, ran %v", got, err, ran)
	}
	if err := state.Wake.Next(ctx, time.Second); err != nil {
		t.Fatalf("the work loop was not woken: %v", err)
	}
}

func TestHarnessReportIgnoredForAnUnknownAgent(t *testing.T) {
	ctx, state := tableTestState(t)
	ignored, err := table.HarnessReportIgnored(ctx, state.Store.Get(), "ghost")
	if err != nil || ignored {
		t.Fatalf("HarnessReportIgnored = %v, %v", ignored, err)
	}
}

func TestReceiptID(t *testing.T) {
	peer := orchd.HostId("peer-a")
	once := "once-1"
	if got := table.ReceiptID(types.RpcRequestContext{Peer: orchd.Some(peer), Once: orchd.Some(once)}); got == nil || *got != "peer-a:once-1" {
		t.Fatalf("ReceiptID = %v", got)
	}
	if got := table.ReceiptID(types.RpcRequestContext{Peer: orchd.Some(peer)}); got != nil {
		t.Fatalf("ReceiptID without once = %v", *got)
	}
	if got := table.ReceiptID(types.RpcRequestContext{}); got != nil {
		t.Fatalf("ReceiptID without peer = %v", *got)
	}
}

func TestOnceReplyReadsTheAnswerAsTheMethodsResult(t *testing.T) {
	receipts := server.NewReceipts(func() float64 { return 60 }, func() time.Time { return time.UnixMilli(0) })
	got, err := table.OnceReply(receipts, "process-live", func() (wire.ProcessLiveResult, error) {
		return wire.ProcessLiveResult{Live: true}, nil
	})
	if err != nil || !got.Live {
		t.Fatalf("onceReply = %+v, %v", got, err)
	}
	replayed, err := table.OnceReply(receipts, "process-live", func() (wire.ProcessLiveResult, error) {
		t.Fatal("a repeated request ran again")
		return wire.ProcessLiveResult{}, nil
	})
	if err != nil || !replayed.Live {
		t.Fatalf("replayed onceReply = %+v, %v", replayed, err)
	}
}

func TestNotifyEventLaysOrchdsFieldsOverTheReport(t *testing.T) {
	params := wire.NotifyParams{Key: "agent-a", OldState: orchd.AgentState("idle"), NewState: orchd.AgentState("asking"), Ts: "2026-01-01T00:00:00.000Z"}
	event, err := table.NotifyEvent(params, orchd.HostIdentity{Id: "host-a", Name: "a", Os: "linux"}, true)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"key":"agent-a"`, `"type":"asking"`, `"askCount":1`} {
		if !contains(string(encoded), want) {
			t.Fatalf("event %s lacks %s", encoded, want)
		}
	}
}

func contains(text, part string) bool {
	for index := 0; index+len(part) <= len(text); index++ {
		if text[index:index+len(part)] == part {
			return true
		}
	}
	return false
}

func TestGovernedAsKeepsAMissingHandlerMissing(t *testing.T) {
	_, state := tableTestState(t)
	if table.GovernedAs(state, nil, false) != nil || table.GovernedAs(state, nil, true) != nil {
		t.Fatal("a missing handler was wrapped")
	}
}

func TestBindersPassTheStateAndTheParams(t *testing.T) {
	ctx, state := tableTestState(t)
	handler := table.WithState(state, func(_ context.Context, got *server.DaemonState, params int) (int, error) {
		if got != state {
			t.Fatal("the handler got another state")
		}
		return params + 1, nil
	})
	if result, err := handler(ctx, 1, nil, types.RpcRequestContext{}); err != nil || result != 2 {
		t.Fatalf("withState = %d, %v", result, err)
	}
	stored := table.WithStore(state, func(_ context.Context, db *store.Store, params int) (int, error) {
		if db != state.Store.Get() {
			t.Fatal("the handler got another store")
		}
		return params, nil
	})
	if result, err := stored(ctx, 5, nil, types.RpcRequestContext{}); err != nil || result != 5 {
		t.Fatalf("withStore = %d, %v", result, err)
	}
	checkWithContextBinder(t, ctx, state)
	none := table.Bare(func(context.Context) (int, error) { return 9, nil })
	if result, err := none(ctx, nil, types.RpcRequestContext{}); err != nil || result != 9 {
		t.Fatalf("bare = %d, %v", result, err)
	}
}

// checkWithContextBinder checks that withContext hands its handler the state and the request's peer.
func checkWithContextBinder(t *testing.T, ctx context.Context, state *server.DaemonState) {
	t.Helper()
	peer := orchd.HostId("peer-a")
	contextual := table.WithContext(state, func(_ context.Context, _ *server.DaemonState, params int, request types.RpcRequestContext) (int, error) {
		if !request.Peer.Set || request.Peer.Value != peer {
			t.Fatal("the handler got another request")
		}
		return params, nil
	})
	if result, err := contextual(ctx, 6, nil, types.RpcRequestContext{Peer: orchd.Some(peer)}); err != nil || result != 6 {
		t.Fatalf("withContext = %d, %v", result, err)
	}
}

func TestRpcHandlersServesEveryMethodOfTheTable(t *testing.T) {
	_, state := tableTestState(t)
	table, err := table.RpcHandlers(state, launch.HostFacts{Os: orchd.HostOsLinux})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"daemon-status", "dispatch", "detach", "reap", "status", "agent-worktree", "peer-drive", "grant", "queue-list"} {
		if table[name] == nil {
			t.Fatalf("the table has no handler for %s", name)
		}
	}
}
