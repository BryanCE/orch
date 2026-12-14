package types

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDoctorConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/doctor.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "CHECK_STATUSES":
				parity.Same(t, call, []CheckStatus{CheckStatusOk, CheckStatusWarn, CheckStatusFail, CheckStatusSkip})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
