package registry_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

// TestDetectPlexerParity checks DetectPlexer against detectPlexer on environments that name no
// plexer or tmux, the two answers that start no program.
func TestDetectPlexerParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/detect.ts") {
		switch call.Fn {
		case "detectPlexer":
			env := parity.Arg[shared.PlexerEnv](t, call, 0)
			parity.Same(t, call, registry.NewRegistryOf().DetectPlexer(context.Background(), env, time.Now, nil))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
