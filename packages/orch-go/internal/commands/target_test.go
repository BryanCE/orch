package commands_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTargetParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/target.ts") {
		switch call.Fn {
		case "resultText":
			parity.Same(t, call, commands.ResultText(parity.Arg[json.RawMessage](t, call, 0)))
		case "die":
			parity.SameError(t, call, refusal.Die(parity.Arg[string](t, call, 0)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}
