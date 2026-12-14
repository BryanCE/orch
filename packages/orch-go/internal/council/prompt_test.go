package council

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPromptParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/prompt.ts") {
		switch call.Fn {
		case "checks":
			checks := make([]map[string]string, len(councilChecks))
			for i, check := range councilChecks {
				checks[i] = map[string]string{"id": check.id, "test": check.test}
			}
			parity.Same(t, call, checks)
		case "memberPrompt":
			parity.Same(t, call, MemberPrompt(parity.Arg[MemberRound](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
