package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStatusSpeaksForTaskParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/work-loop.ts")
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "statusSpeaksForTask":
				status := parity.Arg[*server.StatusStamp](t, call, 0)
				task := parity.Arg[orchd.Task](t, call, 1)
				parity.Same(t, call, server.StatusSpeaksForTask(status, task))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
