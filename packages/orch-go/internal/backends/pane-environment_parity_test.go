package backends

import (
	"context"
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
				parity.Same(t, call, ResolvePaneHandle(context.Background(), nil, id, backendID, nil))
			case "hasPaneHandle":
				parity.Same(t, call, HasPaneHandle(context.Background(), nil, id, backendID, nil))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
