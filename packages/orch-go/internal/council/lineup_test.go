package council

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLineupParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/lineup.ts") {
		switch call.Fn {
		case "councilLineup":
			parity.Same(t, call, CouncilLineup(parity.Arg[string](t, call, 0), parity.Arg[map[types.AdapterId][]string](t, call, 1)))
		case "memberTabs":
			parity.Same(t, call, MemberTabs(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[int](t, call, 2)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
