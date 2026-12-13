package codex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEventsParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/extensions/codex/events.ts") {
		switch recorded.Fn {
		case "codexStateFallback":
			input := parity.Arg[types.StateDetectionInput](t, recorded, 0)
			parity.Same(t, recorded, CodexStateFallback(input))
		case "detectCodexState":
			input := parity.Arg[types.StateDetectionInput](t, recorded, 0)
			parity.Same(t, recorded, DetectCodexState(input))
		case "extractCodexResult":
			input := parity.Arg[CodexResultExtractionInput](t, recorded, 0)
			parity.Same(t, recorded, ExtractCodexResult(input))
		case "readCodexSessionView":
			var path *string
			if len(recorded.Args) > 0 {
				path = parity.Arg[*string](t, recorded, 0)
			}
			parity.Same(t, recorded, ReadCodexSessionView(path))
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

func TestReadCodexSessionViewReadsTheProvidedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(path, []byte(`{"role":"assistant","content":"session answer"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	view := ReadCodexSessionView(&path)
	if view == nil || view.State == nil || *view.State != orchd.AgentStateWorking || view.LastText == nil || *view.LastText != "session answer" {
		t.Fatalf("unexpected session view: %#v", view)
	}
}
