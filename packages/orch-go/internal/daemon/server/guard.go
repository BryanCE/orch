package server

import (
	"context"
	"os"
	"runtime"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// GuardOf is this orchd's grant guard: garm while it holds a signer, otherwise orch's own grants. It is
// the registry's choice over this orchd's store, clock, environment, package root, OS, architecture and
// process runner.
func GuardOf(ctx context.Context, state *DaemonState, settings types.GrantSettings) (types.Guard, error) {
	now := func() float64 { return float64(time.Now().UnixMilli()) }
	return registry.GuardOf(ctx, state.Directory, state.Store.Get(), settings, now, os.Getenv, os.Environ(), state.PackageRoot(), runtime.GOOS, runtime.GOARCH, run.Exec)
}
