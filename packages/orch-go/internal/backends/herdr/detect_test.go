package herdr_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

func TestDetectEnvironmentParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/detect.ts") {
		env := parity.Arg[shared.PlexerEnv](t, call, 0)
		switch call.Fn {
		case "herdrEnvironmentPresent":
			parity.Same(t, call, herdr.HerdrEnvironmentPresent(env))
		case "callerPaneHandle":
			parity.Same(t, call, herdr.CallerPaneHandle(env))
		case "insideHerdr":
			parity.Same(t, call, herdr.InsideHerdr(env))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
