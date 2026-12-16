package notify_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEventParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/notify/event.ts") {
		parity.Same(t, call, notify.EventState(parity.Arg[notify.View](t, call, 0)))
	}
}
