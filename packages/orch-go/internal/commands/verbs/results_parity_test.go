package verbs_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHumanResultParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/results.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "humanResult":
				payload := parity.Arg[json.RawMessage](t, call, 0)
				parity.Same(t, call, verbs.HumanResult(payload))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
