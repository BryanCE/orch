package agent

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPresencePureParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent/presence.ts") {
		switch call.Fn {
		case "LAST_TEXT_MAX":
			parity.Same(t, call, LAST_TEXT_MAX)
		case "isAssistantMessageLike":
			parity.Same(t, call, IsAssistantMessageLike(parity.Arg[json.RawMessage](t, call, 0)))
		case "extractText":
			parity.Same(t, call, ExtractText(parity.Arg[json.RawMessage](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestPresenceExtractText(t *testing.T) {
	got := ExtractText(json.RawMessage(`[{"type":"text","text":"a"},{"type":"image"},{"type":"text","text":""}]`))
	if got != "a\n" {
		t.Fatalf("ExtractText = %q", got)
	}
}
