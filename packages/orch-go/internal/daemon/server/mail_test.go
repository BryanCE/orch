package server

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func mailStore(t *testing.T) *store.Store {
	t.Helper()
	db, err := store.Open(context.Background(), t.TempDir(), time.Second)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestLeadOfAnUnknownAgentIsEmpty(t *testing.T) {
	lead, err := LeadOf(context.Background(), mailStore(t), "no-such-agent")
	if err != nil {
		t.Fatal(err)
	}
	if lead != "" {
		t.Fatalf("LeadOf = %q, want empty", lead)
	}
}

func TestMessageEdgeValid(t *testing.T) {
	for _, edge := range []MessageEdge{MessageEdgeAcross, MessageEdgeUp, MessageEdgeDown} {
		if !edge.Valid() {
			t.Errorf("%q is not valid", edge)
		}
	}
	if MessageEdge("sideways").Valid() {
		t.Error("sideways is valid")
	}
}

func TestOutboxPayloadOfReadsEveryStoredForm(t *testing.T) {
	want := OutboxPayload{Action: "message", From: "a", Sender: "alpha", Text: "hello"}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	for name, payload := range map[string]any{
		"raw":     json.RawMessage(encoded),
		"bytes":   encoded,
		"text":    string(encoded),
		"decoded": want,
	} {
		got, ok := outboxPayloadOf(payload)
		if !ok {
			t.Errorf("%s: payload not read", name)
			continue
		}
		if got.Action != "message" || got.From != "a" || got.Sender != "alpha" || got.Text != "hello" {
			t.Errorf("%s: payload = %+v", name, got)
		}
	}
	if _, ok := outboxPayloadOf("not json"); ok {
		t.Error("a payload that is not JSON was read")
	}
}

func TestQueueMessageWritesTheOutboxRow(t *testing.T) {
	ctx := context.Background()
	db := mailStore(t)
	queued, err := QueueMessage(ctx, db, types.OrchSettingsFleet{CrossSpace: true}, "target", MessageBody{From: "from", Sender: "sender", Text: "result"}, nil)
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
	payload, ok := outboxPayloadOf(row.Payload)
	if !ok || payload.Action != "message" || payload.From != "from" || payload.Sender != "sender" || payload.Text != "result" {
		t.Fatalf("outbox payload = %+v", payload)
	}
}

func TestReadMailRefusesAnUnregisteredCaller(t *testing.T) {
	_, err := ReadMail(context.Background(), mailStore(t), orchd.Caller{Pid: int64(os.Getpid())}, "abc")
	if err == nil {
		t.Fatal("ReadMail answered for a caller orchd does not know")
	}
	if !strings.Contains(err.Error(), "registered caller") {
		t.Fatalf("ReadMail error = %v", err)
	}
}
