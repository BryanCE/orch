package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPrerequisitesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/prerequisites.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "posix":
				command := parity.Arg[string](t, call, 0)
				parity.Same(t, call, shared.Posix(command))
			case "everywhere":
				command := parity.Arg[string](t, call, 0)
				parity.Same(t, call, shared.Everywhere(command))
			case "installCommand":
				entry := parity.Arg[*types.Prerequisite](t, call, 0)
				nixos := parity.Arg[bool](t, call, 1)
				os := parity.Arg[types.HostOs](t, call, 2)
				parity.Same(t, call, shared.InstallCommand(entry, nixos, os))
			case "repickCommand":
				harnessID := parity.Arg[string](t, call, 0)
				parity.Same(t, call, shared.RepickCommand(types.AdapterId(harnessID)))
			case "signedOutFix":
				harnessID := parity.Arg[string](t, call, 0)
				signIn := parity.Arg[orchd.Optional[string]](t, call, 1)
				parity.Same(t, call, shared.SignedOutFix(types.AdapterId(harnessID), signIn))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
