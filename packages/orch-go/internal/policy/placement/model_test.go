package placement

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestModelParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/model.ts") {
		switch call.Fn {
		case "modelNames":
			parity.Same(t, call, ModelNames(parity.Arg[orchd.HarnessModel](t, call, 0)))
		case "isAllowedModel":
			parity.Same(t, call, IsAllowedModel(parity.Arg[types.OrchSettings](t, call, 0), parity.Arg[types.AdapterId](t, call, 1), parity.Arg[orchd.HarnessModel](t, call, 2)))
		case "expandModelSpec":
			parity.Same(t, call, ExpandModelSpec(parity.Arg[types.OrchSettings](t, call, 0), parity.Arg[types.AdapterId](t, call, 1), parity.Arg[[]orchd.HarnessModel](t, call, 2), parity.Arg[string](t, call, 3)))
		case "assertModelListed":
			err := AssertModelListed(parity.Arg[types.AdapterId](t, call, 0), parity.Arg[[]orchd.HarnessModel](t, call, 1), parity.Arg[string](t, call, 2))
			parity.SameError(t, call, err)
		default:
			t.Fatalf("unknown parity function %s", call.Fn)
		}
	}
}
