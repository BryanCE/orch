package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPlanSectionsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/plan-sections.ts") {
		parity.Same(t, call, commands.PlanSections(parity.Arg[string](t, call, 0)))
	}
}
