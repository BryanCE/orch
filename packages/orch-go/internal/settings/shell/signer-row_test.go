package shell_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSignerRowParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/signer-row.ts") {
		switch call.Fn {
		case "isSignerChoice":
			value := parity.Arg[string](t, call, 0)
			parity.Same(t, call, shell.IsSignerChoice(value))
		case "withSignerRow":
			rows := parity.Arg[[]types.EditorSetting](t, call, 0)
			signer := parity.Arg[shell.SignerRow](t, call, 1)
			parity.Same(t, call, shell.WithSignerRow(rows, signer))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
