package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostLineParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/agent-read.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "hostLine":
				host := parity.Arg[orchd.Optional[string]](t, call, 0)
				parity.Same(t, call, commands.HostLine(host))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
