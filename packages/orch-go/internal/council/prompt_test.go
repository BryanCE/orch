package council

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPromptParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/prompt.ts") {
		switch call.Fn {
		case "memberPrompt":
			parity.Same(t, call, MemberPrompt(parity.Arg[MemberRound](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
