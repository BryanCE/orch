package server_test

import (
	"context"
	"sync"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
)

// parityAdapter is the real adapter the parity script names by id, with its acp role or its server role
// dropped when the script asks.

// withRecordedPassword is env with the server password the TypeScript run recorded. The opencode adapter
// mints a random password once per process, so two processes never agree on its value; the test checks
// that Go holds one and compares everything else.

// TestSessionAgentsRegistry runs the held-session registry with entries the test made, so no process starts.
func TestSessionAgentsRegistry(t *testing.T) {
	var sessions server.HeldSessions
	var mu sync.Mutex
	ended := map[string]int{}
	entries := map[string]*server.SessionEntry{}
	for _, key := range []string{"agent-a", "agent-b"} {
		entry := server.NewSessionEntry(key == "agent-a", func(context.Context) error {
			mu.Lock()
			defer mu.Unlock()
			ended[key]++
			return nil
		})
		entries[key] = entry
		sessions.Set(key, entry)
	}
	if !sessions.Holds("agent-a") || !sessions.SharesProcess("agent-a") {
		t.Fatal("agent-a is held and shares its process")
	}
	if !sessions.Holds("agent-b") || sessions.SharesProcess("agent-b") {
		t.Fatal("agent-b is held and does not share its process")
	}
	if err := sessions.EndAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ended["agent-a"] != 1 || ended["agent-b"] != 1 {
		t.Fatalf("ends = %v, want each held session ended once", ended)
	}
	if err := sessions.End(context.Background(), "agent-missing"); err != nil {
		t.Fatalf("ending a key nothing holds = %v, want nil", err)
	}
}

// textAt is the text a decoded record holds at key, and false when it holds no text there.
