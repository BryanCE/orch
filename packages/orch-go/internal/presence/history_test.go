package presence

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHistoryParity(t *testing.T) {
	root := t.TempDir()
	book := NewBook(func(error) {})
	for _, call := range parity.Calls(t, "scripts/parity/presence/history.ts", root) {
		key := "agent"
		orchDir := types.OrchDir(root)
		var got any
		switch call.Fn {
		case "presenceRoot":
			got = PresenceRoot(parity.Arg[types.OrchDir](t, call, 0))
		case "presenceAgentDir":
			got = PresenceAgentDir(parity.Arg[string](t, call, 0), parity.Arg[types.OrchDir](t, call, 1))
		case "reportHistoryFailures":
		case "writeResult":
			book.WriteResult(key, orchDir, parity.Arg[types.PresenceRecord](t, call, 2))
		case "appendOutcome":
			book.AppendOutcome(key, orchDir, parity.Arg[types.PresenceRecord](t, call, 2))
		case "appendStatusHistory":
			book.AppendStatusHistory(key, orchDir, parity.Arg[types.PresenceRecord](t, call, 2))
		case "appendScore":
			book.AppendScore(key, orchDir, parity.Arg[types.PresenceRecord](t, call, 2))
		case "flushPresenceHistory":
			book.FlushPresenceHistory()
			assertHistoryLines(t, root)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, got)
	}
}

func assertHistoryLines(t *testing.T, root string) {
	t.Helper()
	for _, name := range []string{results_file, outcomes_file, status_log_file, scores_file} {
		path := root + string(os.PathSeparator) + "agents" + string(os.PathSeparator) + "agent" + string(os.PathSeparator) + name
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if len(data) == 0 {
			t.Errorf("%s is empty", name)
		}
	}
}
