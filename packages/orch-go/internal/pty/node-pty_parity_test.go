package pty

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestNodePtyParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/pty/node-pty.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "nodePtyProvider":
				parity.Same(t, call, NodePtyProvider{Logger: logtest.NewRecorder()})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
