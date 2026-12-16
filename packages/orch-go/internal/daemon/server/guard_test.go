package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGuardOfAnOrchdWithNoSignerIsOrchsOwnGrants(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	guard, err := GuardOf(ctx, &DaemonState{Directory: types.OrchDir(dir), Store: handle, Root: t.TempDir()}, types.GrantSettings{})
	if err != nil || guard.GrantLayerGuard == nil {
		t.Fatalf("guard %v err %v", guard, err)
	}
}
