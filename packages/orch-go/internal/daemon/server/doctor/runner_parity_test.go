package doctor_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestApplyFixesParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/runner.ts", t.TempDir())
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "applyFixes":
				results := parity.Arg[[]types.CheckResult](t, call, 0)
				got, err := doctor.ApplyFixes(results)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
