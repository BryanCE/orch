package hosts_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostGreetingParity(t *testing.T) {
	previousName, previousVersion := buildstamp.PackageName, buildstamp.PackageVersion
	t.Cleanup(func() { buildstamp.PackageName, buildstamp.PackageVersion = previousName, previousVersion })
	buildstamp.PackageName, buildstamp.PackageVersion = "@bryance/orch", "0.1.0"
	for _, call := range parity.LiveCalls(t, "scripts/parity/hosts/greeting.ts") {
		switch call.Fn {
		case "hostGreeting":
			got, err := hosts.HostGreeting()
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
