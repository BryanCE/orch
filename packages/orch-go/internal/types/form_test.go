package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestFormParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/types/form.ts") {
		switch c.Fn {
		case "isFormId":
			parity.Same(t, c, types.IsFormId(parity.Arg[string](t, c, 0)))
		case "nativeForm":
			parity.Same(t, c, types.NativeForm(parity.Arg[[]types.StdioKind](t, c, 0)))
		case "offersForm":
			parity.Same(t, c, types.OffersForm(parity.Arg[[]types.StdioKind](t, c, 0), parity.Arg[types.FormId](t, c, 1)))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
