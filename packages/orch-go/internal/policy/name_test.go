package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestNameParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/name.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "assertValidAgentName":
				parity.SameError(t, call, policy.AssertValidAgentName(parity.Arg[string](t, call, 0)))
			case "assertNameFree":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				presence := parity.Arg[map[string]*orchd.PresenceEntry](t, call, 1)
				name := parity.Arg[string](t, call, 2)
				space := parity.Arg[orchd.Optional[string]](t, call, 3)
				parity.SameError(t, call, policy.AssertNameFree(views, presence, name, space))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
