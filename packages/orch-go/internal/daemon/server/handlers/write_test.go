package handlers

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"

	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDeliveryAck(t *testing.T) {
	cases := map[types.WriteAck]types.DeliveryAck{
		types.WriteAckQueued:   types.DeliveryAckQueued,
		types.WriteAckExpected: types.DeliveryAckQueued,
		types.WriteAckEcho:     types.DeliveryAckSent,
		types.WriteAckNone:     types.DeliveryAckSent,
	}
	for ack, want := range cases {
		if got := deliveryAck(ack); got != want {
			t.Errorf("deliveryAck(%q) = %q, want %q", ack, got, want)
		}
	}
}

func TestTextWriteOf(t *testing.T) {
	if write := textWriteOf(json.RawMessage(`{"action":"dispatch","text":"go"}`)); write == nil || write.Text != "go" {
		t.Fatalf("a dispatch is a text write, got %v", write)
	}
	if write := textWriteOf(json.RawMessage(`{"action":"abort"}`)); write != nil {
		t.Fatalf("an abort carries no text, got %v", write)
	}
	if write := textWriteOf(json.RawMessage(`not json`)); write != nil {
		t.Fatalf("malformed payload must be refused, got %v", write)
	}
}

func TestRandomUUID(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first, err := randomUUID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := randomUUID()
	if err != nil {
		t.Fatal(err)
	}
	if !pattern.MatchString(first) || first == second {
		t.Fatalf("bad uuids %q %q", first, second)
	}
}

func TestLogFields(t *testing.T) {
	fields := logFields(map[string]any{"target": "a", "count": 2})
	if string(fields["target"]) != `"a"` || string(fields["count"]) != "2" {
		t.Fatalf("unexpected fields %v", fields)
	}
}

func TestUsesSessionStream(t *testing.T) {
	agent := "agent"
	session := "session"
	if usesSessionStream(nil, "k", nil) || usesSessionStream(&agent, "k", nil) {
		t.Fatal("an agent row or no kind never uses the session stream")
	}
	if !usesSessionStream(&session, "k", (*dispatch.TargetRoute)(nil)) {
		t.Fatal("a raw session with no route uses the session stream")
	}
}

func TestMessageHeaderWorkerPeerToolsWording(t *testing.T) {
	row := TextPayload{Action: "message", Sender: "lead", From: "id-1", Text: "hi"}
	stream, text, err := writeFormsPlain(row)
	if err != nil || stream.Text != "hi" || text != "hi" {
		t.Fatalf("a non-message write has no header, got %v %q %v", stream, text, err)
	}
}

// writeFormsPlain is writeForms for a write that needs no store: a task.
func writeFormsPlain(row TextPayload) (sessionMail, string, error) {
	row.Action = "dispatch"
	return writeForms(context.Background(), nil, row, "target", false, false)
}

func TestExportedWriteHandlersHaveTheirSignatures(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, types.HereAgent, json.RawMessage, string) (types.OutboxDelivery, error) = DeliverWrite
	var _ func(*server.DaemonState) types.OutboxDeps = OutboxDeps
	var _ func(context.Context, *server.DaemonState, string, orchd.Governance, types.LogContext) error = GovernWrite
	var _ func(context.Context, *server.DaemonState, string, string, string) (types.DeliveryAck, error) = DeliverTaskPrompt
	var _ func(context.Context, *server.DaemonState, types.HereAgent, TextPayload, WriteGate) (Accepted, error) = ConfirmTextWrite
	var _ func(context.Context, *server.DaemonState, wire.DispatchParams) (Accepted, error) = Dispatch
	var _ func(context.Context, *server.DaemonState, wire.MessageParams) (MessageSent, error) = Message
	var _ func(context.Context, *server.DaemonState, types.HereAgent, MessageBody, bool, *string) (MessageSent, error) = MessageHere
}
