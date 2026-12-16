package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestWorktreeParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/types/worktree.ts") {
		parity.Same(t, c, types.WorktreeProviderId(parity.Arg[string](t, c, 0)).Valid())
	}
}
