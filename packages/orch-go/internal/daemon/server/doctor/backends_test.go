package doctor_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestBackendDoctorParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/daemon/server/doctor/backends.ts") {
		switch recorded.Fn {
		case "backendCapabilitiesVerdict":
			parity.Same(t, recorded, doctor.BackendCapabilitiesVerdict(parity.Arg[[]types.DoctorBackendReport](t, recorded, 0), parity.Arg[orchd.Optional[string]](t, recorded, 1)))
		case "backendVersionsVerdict":
			parity.Same(t, recorded, doctor.BackendVersionsVerdict(parity.Arg[[]types.BackendVersionObservation](t, recorded, 0)))
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}
