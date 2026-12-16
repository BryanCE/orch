package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDoctorConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/doctor.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "CHECK_STATUSES":
				parity.Same(t, call, []types.CheckStatus{types.CheckStatusOk, types.CheckStatusWarn, types.CheckStatusFail, types.CheckStatusSkip})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
