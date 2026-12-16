package hosts_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostIdentityParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/hosts/identity.ts") {
		switch call.Fn {
		case "hostIdentity":
			got, err := hosts.HostIdentity()
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "boxHostIds":
			got, err := hosts.BoxHostIDs()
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
