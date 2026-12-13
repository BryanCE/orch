package shell

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func TestSignerRowParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/signer-row.ts") {
		switch call.Fn {
		case "isSignerChoice":
			value := parity.Arg[string](t, call, 0)
			parity.Same(t, call, IsSignerChoice(value))
		case "withSignerRow":
			rows := parity.Arg[[]settings.EditorSetting](t, call, 0)
			signer := parity.Arg[SignerRow](t, call, 1)
			parity.Same(t, call, WithSignerRow(rows, signer))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
