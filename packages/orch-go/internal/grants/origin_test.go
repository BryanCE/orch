package grants_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOriginParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/grants/origin.ts") {
		switch call.Fn {
		case "constants":
			parity.Same(t, call, map[string]string{"askedBy": grants.AskedByParam, "forHost": grants.ForHostParam})
		case "originAction":
			parity.Same(t, call, grants.OriginAction(parity.Arg[types.GrantAction](t, call, 0), orchd.HostId(parity.Arg[string](t, call, 1))))
		case "forHostAction":
			parity.Same(t, call, grants.ForHostAction(parity.Arg[orchd.GrantRequest](t, call, 0), parity.Arg[string](t, call, 1)))
		case "isLinkedRequest":
			parity.Same(t, call, grants.IsLinkedRequest(parity.Arg[orchd.GrantRequest](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
