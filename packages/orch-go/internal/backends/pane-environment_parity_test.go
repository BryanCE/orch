package backends_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPaneEnvironmentParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/pane-environment.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			id := parity.Arg[*string](t, call, 0)
			backendID := types.BackendId(parity.Arg[string](t, call, 2))
			switch call.Fn {
			case "resolvePaneHandle":
				parity.Same(t, call, backends.ResolvePaneHandle(context.Background(), nil, id, backendID))
			case "hasPaneHandle":
				parity.Same(t, call, backends.HasPaneHandle(context.Background(), nil, id, backendID))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
