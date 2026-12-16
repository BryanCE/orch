package handlers_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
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
		if got := handlers.XDeliveryAck(ack); got != want {
			t.Errorf("deliveryAck(%q) = %q, want %q", ack, got, want)
		}
	}
}

func TestTextWriteOf(t *testing.T) {
	if write := handlers.XTextWriteOf(json.RawMessage(`{"action":"dispatch","text":"go"}`)); write == nil || write.Text != "go" {
		t.Fatalf("a dispatch is a text write, got %v", write)
	}
	if write := handlers.XTextWriteOf(json.RawMessage(`{"action":"abort"}`)); write != nil {
		t.Fatalf("an abort carries no text, got %v", write)
	}
	if write := handlers.XTextWriteOf(json.RawMessage(`not json`)); write != nil {
		t.Fatalf("malformed payload must be refused, got %v", write)
	}
}

func TestUsesSessionStream(t *testing.T) {
	agent := "agent"
	session := "session"
	if handlers.XUsesSessionStream(&links.Held{}, nil, "k", nil) || handlers.XUsesSessionStream(&links.Held{}, &agent, "k", nil) {
		t.Fatal("an agent row or no kind never uses the session stream")
	}
	if !handlers.XUsesSessionStream(&links.Held{}, &session, "k", (*dispatch.TargetRoute)(nil)) {
		t.Fatal("a raw session with no route uses the session stream")
	}
}

func TestMessageHeaderWorkerPeerToolsWording(t *testing.T) {
	row := handlers.XTextPayload{Action: "message", Sender: "lead", From: "id-1", Text: "hi"}
	stream, text, err := writeFormsPlain(row)
	if err != nil || stream.Text != "hi" || text != "hi" {
		t.Fatalf("a non-message write has no header, got %v %q %v", stream, text, err)
	}
}

// writeFormsPlain is writeForms for a write that needs no store: a task.
func writeFormsPlain(row handlers.XTextPayload) (handlers.XSessionMail, string, error) {
	row.Action = "dispatch"
	return handlers.XWriteForms(context.Background(), nil, row, "target", false, false)
}

func TestExportedWriteHandlersHaveTheirSignatures(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, types.HereAgent, json.RawMessage, types.DeliveryId) (types.OutboxDelivery, error) = handlers.XDeliverWrite
	var _ func(*server.DaemonState) server.Outbox = handlers.Outbox
	var _ func(context.Context, *server.DaemonState, string, orchd.Governance, types.Logger) error = handlers.GovernWrite
	var _ func(context.Context, *server.DaemonState, string, string, string) (types.DeliveryAck, error) = handlers.DeliverTaskPrompt
	var _ func(context.Context, *server.DaemonState, types.HereAgent, types.OutboxPayload, handlers.XWriteGate) (handlers.Accepted, error) = handlers.XConfirmTextWrite
	var _ func(context.Context, *server.DaemonState, wire.DispatchParams) (handlers.Accepted, error) = handlers.Dispatch
	var _ func(context.Context, *server.DaemonState, wire.MessageParams) (handlers.XMessageSent, error) = handlers.Message
	var _ func(context.Context, *server.DaemonState, types.HereAgent, handlers.XMessageBody, bool, types.QuestionId) (handlers.XMessageSent, error) = handlers.XMessageHere
}
