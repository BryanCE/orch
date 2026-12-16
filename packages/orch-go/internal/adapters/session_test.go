package adapters_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestSessionMissingPath(t *testing.T) {
	data := adapters.ParseSession(orchd.Optional[string]{})
	if data.Exists || data.Path != "" || data.Entries == nil {
		t.Fatalf("unexpected empty session: %#v", data)
	}
}

func TestSessionCountsAMessageStampedWithMilliseconds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	line := `{"type":"message","timestamp":"2026-07-20T10:00:02Z","message":{"role":"assistant","timestamp":1784541602000,"content":[{"type":"text","text":"ready"}],"usage":{"input":3,"output":1}}}` + "\n"
	if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	data := adapters.ParseSession(orchd.Some(path))
	if data.Turns != 1 || !data.LastAssistant.Set || data.LastAssistant.Value != "ready" {
		t.Fatalf("ParseSession = %#v, want one turn with the answer", data)
	}
}
