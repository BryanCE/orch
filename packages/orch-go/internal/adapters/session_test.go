package adapters

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

func TestSessionParity(t *testing.T) {
	dir, err := os.MkdirTemp("", "orch-session-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	calls := parity.Calls(t, "scripts/parity/session.ts", dir)
	for _, call := range calls {
		switch call.Fn {
		case "parseSession":
			var path *string
			if len(call.Args) > 0 && string(call.Args[0]) != "null" {
				original := parity.Arg[string](t, call, 0)
				path = &original
			}
			parity.Same(t, call, ParseSession(path))
		case "blockText":
			parity.Same(t, call, BlockText(parity.Arg[*schema.Value](t, call, 0)))
		case "isToolCallContentBlock":
			parity.Same(t, call, IsToolCallContentBlock(parity.Arg[*schema.Value](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %s", call.Fn)
		}
	}
}

func TestSessionMissingPath(t *testing.T) {
	data := ParseSession(nil)
	if data.Exists || data.Path != "" || data.Entries == nil {
		t.Fatalf("unexpected empty session: %#v", data)
	}
}
