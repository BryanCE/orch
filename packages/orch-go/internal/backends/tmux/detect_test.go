package tmux_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDetectParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/tmux/detect.ts") {
		env := parity.Arg[map[string]string](t, call, 0)
		switch call.Fn {
		case "insideTmux":
			parity.Same(t, call, tmux.InsideTmux(env))
		case "callerTmuxPane":
			parity.Same(t, call, tmux.CallerTmuxPane(env))
		case "detectTmux":
			parity.Same(t, call, tmux.DetectTmux(env))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
