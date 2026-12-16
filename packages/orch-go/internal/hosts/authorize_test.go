package hosts_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAuthorizeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/hosts/authorize.ts") {
		switch call.Fn {
		case "announcesWindows":
			parity.Same(t, call, hosts.AnnouncesWindows(parity.Arg[orchd.Optional[string]](t, call, 0)))
		case "authorizeArgv":
			got, err := hosts.AuthorizeArgv(parity.Arg[types.OrchDir](t, call, 0), parity.Arg[orchd.Host](t, call, 1), parity.Arg[hosts.LinkSshSettings](t, call, 2), parity.Arg[string](t, call, 3), parity.Arg[orchd.HostId](t, call, 4))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "authorizeStep":
			got, err := hosts.AuthorizeStep(parity.Arg[orchd.Host](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[orchd.HostId](t, call, 2))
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
