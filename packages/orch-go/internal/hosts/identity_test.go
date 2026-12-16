package hosts

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostIdentityParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/hosts/identity.ts") {
		switch call.Fn {
		case "hostIdentity":
			got, err := HostIdentity()
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "boxHostIds":
			got, err := BoxHostIDs()
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
