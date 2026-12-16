package council_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/council"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPromptParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/prompt.ts") {
		switch call.Fn {
		case "checks":
			var checks []map[string]string
			for check := council.CheckOwner; check <= council.LastCheck; check++ {
				id, test := check.text()
				checks = append(checks, map[string]string{"id": id, "test": test})
			}
			parity.Same(t, call, checks)
		case "memberPrompt":
			parity.Same(t, call, council.MemberPrompt(parity.Arg[council.MemberRound](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
