package registry

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DetectPlexer returns the first detected plexer from the forwarded environment markers.
func (r *Registry) DetectPlexer(ctx context.Context, env shared.PlexerEnv, now func() time.Time, runner run.Runner) *types.DetectedPlexer {
	if found := herdr.DetectHerdr(ctx, env, now, runner, r.observe); found != nil {
		return found
	}
	if found := tmux.DetectTmux(map[string]string(env)); found != nil {
		return found
	}
	return orca.DetectOrca(ctx, env, now, runner, r.observe)
}
