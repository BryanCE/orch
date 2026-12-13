package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGuardOfAnOrchdWithNoSignerIsOrchsOwnGrants(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle, err := store.OpenHandle(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	guard, err := GuardOf(ctx, &DaemonState{Directory: types.OrchDir(dir), Store: handle, Root: t.TempDir()}, types.GrantSettings{})
	if err != nil || guard == nil {
		t.Fatalf("guard %v err %v", guard, err)
	}
}
