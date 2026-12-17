package agent

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestPresenceDeliveryRejectsUnknownAction(t *testing.T) {
	var raw orchd.BridgeMessage
	if err := json.Unmarshal([]byte(`{"action":"unexpected"}`), &raw); err != nil {
		t.Fatal(err)
	}
	if _, err := decodeDeliveryPayload(raw); err == nil {
		t.Fatal("unknown delivery action was accepted")
	}
}

func TestPresenceExtractText(t *testing.T) {
	got := ExtractText(json.RawMessage(`[{"type":"text","text":"a"},{"type":"image"},{"type":"text","text":""}]`))
	if got != "a\n" {
		t.Fatalf("ExtractText = %q", got)
	}
}
