package backends

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSharedHUDParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/backends/shared-hud.ts")
	for _, call := range calls {
		switch call.Fn {
		case "resolveHudPane":
			id := parity.Arg[*string](t, call, 0)
			got := ResolveHudPane(context.Background(), nil, id, types.BackendId(parity.Arg[string](t, call, 2)), nil)
			parity.Same(t, call, got)
		case "isHudPaneActive":
			id := parity.Arg[*string](t, call, 0)
			got := IsHudPaneActive(context.Background(), nil, id, types.BackendId(parity.Arg[string](t, call, 2)), nil)
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
