package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestPeerViewParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/peer-view.ts", dir)
	db, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	}()
	for _, call := range calls {
		ownKey := parity.Arg[string](t, call, 0)
		keys := parity.Arg[[]string](t, call, 1)
		allSpaces := parity.Arg[bool](t, call, 2)
		project := parity.Arg[*string](t, call, 3)
		got, err := PeerView(t.Context(), db, presence.NewBook(func(error) {}), ownKey, keys, allSpaces, project)
		if err != nil {
			t.Fatalf("PeerView: %v", err)
		}
		parity.Same(t, call, got)
	}
}
