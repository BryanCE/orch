package agent_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPresencePureParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent/presence.ts") {
		switch call.Fn {
		case "LAST_TEXT_MAX":
			parity.Same(t, call, agent.Last_text_max)
		case "isAssistantMessageLike":
			parity.Same(t, call, agent.IsAssistantMessageLike(parity.Arg[json.RawMessage](t, call, 0)))
		case "extractText":
			parity.Same(t, call, agent.ExtractText(parity.Arg[json.RawMessage](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestPresenceExtractText(t *testing.T) {
	got := agent.ExtractText(json.RawMessage(`[{"type":"text","text":"a"},{"type":"image"},{"type":"text","text":""}]`))
	if got != "a\n" {
		t.Fatalf("ExtractText = %q", got)
	}
}
