package codex_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/codex"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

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
