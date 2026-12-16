package spawn_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRefuseModelChangeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/spawn/models.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "refuseModelChange":
				harness := parity.Arg[types.AdapterId](t, call, 0)
				admitted := parity.Arg[spawn.AdmittedModel](t, call, 1)
				launched := parity.Arg[orchd.Optional[string]](t, call, 2)
				model := parity.Arg[string](t, call, 3)
				parity.SameError(t, call, spawn.RefuseModelChange(harness, admitted, launched, model))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
