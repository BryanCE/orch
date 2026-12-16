package authority_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCloseAuthorityParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/close-authority.ts") {
		switch call.Fn {
		case "callerAuthority":
			kind := parity.Arg[types.CallerKind](t, call, 0)
			var self *types.SelfIdentity
			if raw := call.Args[1]; string(raw) != "null" {
				value := parity.Arg[types.SelfIdentity](t, call, 1)
				self = &value
			}
			parity.Same(t, call, authority.CallerAuthority(kind, self))
		default:
			t.Fatalf("unknown parity function %s", call.Fn)
		}
	}
}
