package processidentity_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLocalProcessParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/local-process.ts") {
		switch call.Fn {
		case "observedHere":
			got, err := processidentity.ObservedHere(parity.Arg[int64](t, call, 0), parity.Arg[orchd.Optional[string]](t, call, 1))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "localProcessOf":
			got, err := processidentity.LocalProcessOf(parity.Arg[orchd.HostedProcess](t, call, 0))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "hostedHere":
			got, err := processidentity.HostedHere(parity.Arg[int64](t, call, 0), parity.Arg[orchd.Optional[string]](t, call, 1))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "hostedPid":
			got, err := processidentity.HostedPid(parity.Arg[int64](t, call, 0))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}
