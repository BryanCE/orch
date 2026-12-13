package hosts

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostGreetingParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/hosts/greeting.ts") {
		switch call.Fn {
		case "hostGreeting":
			got, err := HostGreeting()
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
