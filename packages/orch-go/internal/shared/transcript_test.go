package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTranscriptParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/transcript.ts") {
		switch c.Fn {
		case "ContentText":
			parity.Same(t, c, shared.ContentText(c.Args[0]))
		case "AssistantText":
			parity.Same(t, c, shared.AssistantText(c.Args[0]))
		case "LastAssistantFromJsonl":
			parity.Same(t, c, shared.LastAssistantFromJsonl(parity.Arg[orchd.Optional[string]](t, c, 0)))
		case "TrailingQuestion":
			parity.Same(t, c, shared.TrailingQuestion(parity.Arg[string](t, c, 0)))
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}
