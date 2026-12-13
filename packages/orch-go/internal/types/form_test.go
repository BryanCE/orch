package types

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestFormParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/types/form.ts") {
		switch c.Fn {
		case "isFormId":
			parity.Same(t, c, IsFormId(parity.Arg[string](t, c, 0)))
		case "nativeForm":
			parity.Same(t, c, NativeForm(parity.Arg[[]StdioKind](t, c, 0)))
		case "offersForm":
			parity.Same(t, c, OffersForm(parity.Arg[[]StdioKind](t, c, 0), parity.Arg[FormId](t, c, 1)))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
