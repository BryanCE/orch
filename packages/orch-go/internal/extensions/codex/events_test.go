package codex_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/codex"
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
		case "detectCodexState":
			input := parity.Arg[types.StateDetectionInput](t, recorded, 0)
			parity.Same(t, recorded, codex.DetectCodexState(input))
		case "extractCodexResult":
			input := parity.Arg[codex.CodexResultExtractionInput](t, recorded, 0)
			parity.Same(t, recorded, codex.ExtractCodexResult(input))
		case "readCodexSessionView":
			var path orchd.Optional[string]
			if len(recorded.Args) > 0 {
				path = parity.Arg[orchd.Optional[string]](t, recorded, 0)
			}
			parity.Same(t, recorded, codex.ReadCodexSessionView(path))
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
	view := codex.ReadCodexSessionView(orchd.Some(path))
	if view == nil || view.State == "" || view.State != orchd.AgentStateWorking || view.LastText == "" || view.LastText != "session answer" {
		t.Fatalf("unexpected session view: %#v", view)
	}
}
