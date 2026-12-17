package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGuardOfAnOrchdWithNoSignerIsOrchsOwnGrants(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	guard, err := server.GuardOf(ctx, &server.DaemonState{Directory: types.OrchDir(dir), Store: handle, Root: t.TempDir(), Getenv: func(string) string { return "" }, Environ: func() []string { return nil }, Clock: time.Now}, types.GrantSettings{})
	if err != nil || guard.GrantLayerGuard == nil {
		t.Fatalf("guard %v err %v", guard, err)
	}
}
