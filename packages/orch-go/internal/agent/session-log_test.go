package agent_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestParseSessionLogParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent/session-log.ts") {
		text := parity.Arg[string](t, call, 0)
		entries, err := agent.ParseSessionLog(text)
		if err != nil {
			parity.SameError(t, call, err)
		} else {
			parity.Same(t, call, entries)
		}
	}
}

func TestSessionLogFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "session.jsonl")
	if err := agent.OpenSessionLog(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	held, err := agent.SetAsideSessionLog(path)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) != 0 {
		t.Fatalf("new log = %q, err=%v", data, err)
	}
	if err := held.Restore(); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(path)
	if err != nil || string(data) != "old" {
		t.Fatalf("restored log = %q, err=%v", data, err)
	}
	entry := orchd.SessionViewEntry{Role: "user"}
	if err := agent.AppendSessionEntries(path, []orchd.SessionViewEntry{entry}); err != nil {
		t.Fatal(err)
	}
}
