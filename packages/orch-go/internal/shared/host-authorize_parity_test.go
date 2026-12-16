package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostAuthorizeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/host-authorize.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "authorizedIn":
				output := parity.Arg[string](t, call, 0)
				parity.Same(t, call, shared.AuthorizedIn(output))
			case "reportedOrch":
				output := parity.Arg[string](t, call, 0)
				parity.Same(t, call, shared.ReportedOrch(output))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
