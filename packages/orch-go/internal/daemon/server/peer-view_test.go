package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
)

func TestPeerViewParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/peer-view.ts", dir)
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	for _, call := range calls {
		ownKey := parity.Arg[string](t, call, 0)
		keys := parity.Arg[[]string](t, call, 1)
		allSpaces := parity.Arg[bool](t, call, 2)
		project := parity.Arg[string](t, call, 3)
		got, err := server.PeerView(t.Context(), processplace.NewLiveness(testprobe.Process{}, handle), db, presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), ownKey, keys, allSpaces, project)
		if err != nil {
			t.Fatalf("PeerView: %v", err)
		}
		parity.Same(t, call, got)
	}
}
