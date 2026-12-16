package agent_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
)

func TestPresenceExtractText(t *testing.T) {
	got := agent.ExtractText(json.RawMessage(`[{"type":"text","text":"a"},{"type":"image"},{"type":"text","text":""}]`))
	if got != "a\n" {
		t.Fatalf("ExtractText = %q", got)
	}
}
