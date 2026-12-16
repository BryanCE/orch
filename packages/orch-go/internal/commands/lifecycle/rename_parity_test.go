package lifecycle_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRenamedLineParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/lifecycle/rename.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			oldName := parity.Arg[string](t, call, 0)
			newName := parity.Arg[string](t, call, 1)
			outcome := parity.Arg[orchd.RenameResult](t, call, 2)
			parity.Same(t, call, lifecycle.RenamedLine(oldName, newName, outcome))
		})
	}
}
