package notify

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEventParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/notify/event.ts") {
		parity.Same(t, call, EventState(parity.Arg[View](t, call, 0)))
	}
}
