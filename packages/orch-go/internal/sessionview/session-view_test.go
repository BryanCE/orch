package sessionview

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSessionViewParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/session-view.ts") {
		parity.Same(t, call, SessionViewValue(parity.Arg[*orchd.SessionView](t, call, 0), parity.Arg[string](t, call, 1)))
	}
}
