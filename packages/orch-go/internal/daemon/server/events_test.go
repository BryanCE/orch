package server

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestIsRepeatTransitionParity(t *testing.T) {
	eventPublishMu.Lock()
	published = map[string]int64{}
	lastPublished = map[string]string{}
	eventPublishMu.Unlock()
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/events.ts") {
		switch call.Fn {
		case "isRepeatTransition":
			parity.Same(t, call, IsRepeatTransition(parity.Arg[types.NotifyEvent](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
