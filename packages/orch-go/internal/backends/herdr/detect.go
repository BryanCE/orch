package herdr

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// herdrEnvironmentPresent reports whether env marks the caller as inside herdr.
func herdrEnvironmentPresent(env shared.PlexerEnv) bool { return env["HERDR_ENV"] == "1" }

// callerPaneHandle returns the caller's herdr pane handle, if set.
func callerPaneHandle(env shared.PlexerEnv) orchd.Optional[string] {
	pane, ok := env["HERDR_PANE_ID"]
	return orchd.Maybe(pane, ok)
}

// insideHerdr reports whether env marks the caller as inside herdr.
func insideHerdr(env shared.PlexerEnv) bool {
	return herdrEnvironmentPresent(env) || callerPaneHandle(env).Set
}

// DetectHerdr reports the herdr containing the caller, if any.
func DetectHerdr(ctx context.Context, env shared.PlexerEnv, now func() time.Time, runner run.Runner, observe func(types.ToolExecRecord)) *types.DetectedPlexer {
	if !insideHerdr(env) {
		return nil
	}
	cli := CreateHerdrCli(ctx, runner, now, observe)
	return &types.DetectedPlexer{Plexer: "herdr", Handle: callerPaneHandle(env), PlexerVersion: cli.Version()}
}
