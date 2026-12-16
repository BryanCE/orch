package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPolicyConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/policy.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "THINKING_LEVELS":
				parity.Same(t, call, orchd.ThinkingLevelValues)
			case "ROLES":
				parity.Same(t, call, []types.Role{types.RoleOrch, types.RoleSlave})
			case "CALLER_KINDS":
				parity.Same(t, call, []types.CallerKind{orchd.CallerKindOperator, orchd.CallerKindSession, orchd.CallerKindAgent})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
