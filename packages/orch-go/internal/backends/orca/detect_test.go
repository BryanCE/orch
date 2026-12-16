package orca_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

func TestDetectEnvironmentParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/orca/detect.ts") {
		env := parity.Arg[shared.PlexerEnv](t, call, 0)
		switch call.Fn {
		case "callerOrcaPaneKey":
			parity.Same(t, call, orca.CallerOrcaPaneKey(env))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
