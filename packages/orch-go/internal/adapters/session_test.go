package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

func TestSessionParity(t *testing.T) {
	dir, err := os.MkdirTemp("", "orch-session-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	calls := parity.Calls(t, "scripts/parity/session.ts", dir)
	for _, call := range calls {
		switch call.Fn {
		case "parseSession":
			var path orchd.Optional[string]
			if len(call.Args) > 0 && string(call.Args[0]) != "null" {
				path = orchd.Some(parity.Arg[string](t, call, 0))
			}
			parity.Same(t, call, adapters.ParseSession(path))
		case "blockText":
			parity.Same(t, call, adapters.BlockText(parity.Arg[*schema.Value](t, call, 0)))
		case "isToolCallContentBlock":
			parity.Same(t, call, adapters.IsToolCallContentBlock(parity.Arg[*schema.Value](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %s", call.Fn)
		}
	}
}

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
