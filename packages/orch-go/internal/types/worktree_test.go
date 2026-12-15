package types

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestWorktreeParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/types/worktree.ts") {
		parity.Same(t, c, WorktreeProviderId(parity.Arg[string](t, c, 0)).Valid())
	}
}
