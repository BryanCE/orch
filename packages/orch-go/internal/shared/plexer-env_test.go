package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPlexerEnvParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/plexer-env.ts") {
		if call.Fn != "plexerEnvMarkers" {
			t.Fatalf("unknown function %q", call.Fn)
		}
		parity.Same(t, call, PlexerEnvMarkers(parity.Arg[PlexerEnv](t, call, 0)))
	}
}
