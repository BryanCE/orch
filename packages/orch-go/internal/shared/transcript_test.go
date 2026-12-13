package shared

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTranscriptParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/transcript.ts") {
		switch c.Fn {
		case "ContentText":
			var value any
			if err := json.Unmarshal(c.Args[0], &value); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, ContentText(value))
		case "AssistantText":
			var record map[string]any
			if err := json.Unmarshal(c.Args[0], &record); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, AssistantText(record))
		case "LastAssistantFromJsonl":
			parity.Same(t, c, LastAssistantFromJsonl(parity.Arg[*string](t, c, 0)))
		case "TrailingQuestion":
			parity.Same(t, c, TrailingQuestion(parity.Arg[string](t, c, 0)))
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}
