package herdr

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HerdrEnvironmentPresent reports whether env marks the caller as inside herdr.
func HerdrEnvironmentPresent(env shared.PlexerEnv) bool { return env["HERDR_ENV"] == "1" }

// CallerPaneHandle returns the caller's herdr pane handle, if set.
func CallerPaneHandle(env shared.PlexerEnv) *string {
	pane, ok := env["HERDR_PANE_ID"]
	if !ok {
		return nil
	}
	return &pane
}

// InsideHerdr reports whether env marks the caller as inside herdr.
func InsideHerdr(env shared.PlexerEnv) bool {
	return HerdrEnvironmentPresent(env) || CallerPaneHandle(env) != nil
}

// DetectHerdr reports the herdr containing the caller, if any.
func DetectHerdr(ctx context.Context, env shared.PlexerEnv, now func() time.Time, runner run.Runner, observe func(types.ToolExecRecord)) *types.DetectedPlexer {
	if !InsideHerdr(env) {
		return nil
	}
	cli := CreateHerdrCli(ctx, runner, now, observe)
	return &types.DetectedPlexer{Plexer: "herdr", Handle: CallerPaneHandle(env), PlexerVersion: cli.Version()}
}
