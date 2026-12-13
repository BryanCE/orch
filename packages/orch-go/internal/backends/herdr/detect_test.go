package herdr

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

func TestDetectEnvironmentParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/detect.ts") {
		env := parity.Arg[shared.PlexerEnv](t, call, 0)
		switch call.Fn {
		case "herdrEnvironmentPresent":
			parity.Same(t, call, HerdrEnvironmentPresent(env))
		case "callerPaneHandle":
			parity.Same(t, call, CallerPaneHandle(env))
		case "insideHerdr":
			parity.Same(t, call, InsideHerdr(env))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
