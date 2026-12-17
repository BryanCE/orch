package server_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func mailStore(t *testing.T) *store.Store {
	t.Helper()
	db, err := store.Open(context.Background(), t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })
	return db
}

func TestLeadOfAnUnknownAgentIsNull(t *testing.T) {
	lead, err := server.LeadOf(context.Background(), mailStore(t), "no-such-agent")
	if err != nil {
		t.Fatal(err)
	}
	if lead.Set {
		t.Fatalf("LeadOf = %q, want nil", lead.Value)
	}
}

func TestMessageEdgeValid(t *testing.T) {
	for _, edge := range []server.MessageEdge{server.MessageEdgeAcross, server.MessageEdgeUp, server.MessageEdgeDown} {
		if !edge.Valid() {
			t.Errorf("%q is not valid", edge)
		}
	}
	if server.MessageEdge("sideways").Valid() {
		t.Error("sideways is valid")
	}
}

func TestQueueMessageWritesTheOutboxRow(t *testing.T) {
	ctx := context.Background()
	db := mailStore(t)
	queued, err := server.QueueMessage(ctx, hoststest.Here(t), server.CreateWakeSignal(), db, types.OrchSettingsFleet{CrossSpace: true}, "target", server.MessageBody{From: "from", Sender: "sender", Text: "result"}, time.UnixMilli(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	if queued.ID == "" {
		t.Fatal("QueueMessage returned no id")
	}
	row, err := db.SelectOutboxMessage(ctx, queued.ID)
	if err != nil {
		t.Fatal(err)
	}
	if row == nil || row.Target != "target" {
		t.Fatalf("outbox row = %+v", row)
	}
	payload, ok := types.MessageOf(row.Payload)
	if !ok || payload.From != "from" || payload.Sender != "sender" || payload.Text != "result" {
		t.Fatalf("outbox payload = %+v", payload)
	}
}

func TestReadMailRefusesAnUnregisteredCaller(t *testing.T) {
	_, err := server.ReadMail(context.Background(), hoststest.Here(t), mailStore(t), orchd.Caller{Pid: int64(os.Getpid())}, "abc")
	if err == nil {
		t.Fatal("ReadMail answered for a caller orchd does not know")
	}
	if !strings.Contains(err.Error(), "registered caller") {
		t.Fatalf("ReadMail error = %v", err)
	}
}
