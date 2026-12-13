package groups

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestGroupsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/groups.ts") {
		parity.Same(t, call, GroupsNamed(parity.Arg[[]orchd.BackendGroup](t, call, 0), parity.Arg[string](t, call, 1)))
	}
}
