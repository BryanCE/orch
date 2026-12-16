package spawn_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPlacementDirectParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/placement.ts")
	ctx := context.Background()
	backend := registry.WrapHeadless(headless.NewHeadlessBackend(nil, func(error) {}))
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "findGroupInSpace":
				target := parity.Arg[string](t, call, 0)
				got, err := spawn.FindGroupInSpace(ctx, backend, orchd.Optional[string]{}, target)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
