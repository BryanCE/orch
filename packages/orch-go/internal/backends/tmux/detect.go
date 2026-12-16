package tmux

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// insideTmux reports whether env marks the caller as inside tmux.
func insideTmux(env map[string]string) bool { return env["TMUX"] != "" }

// callerTmuxPane returns the caller's tmux pane, if set.
func callerTmuxPane(env map[string]string) orchd.Optional[string] {
	pane, ok := env["TMUX_PANE"]
	return orchd.Maybe(pane, ok)
}

// DetectTmux reports the tmux containing the caller, if any.
func DetectTmux(env map[string]string) *types.DetectedPlexer {
	if !insideTmux(env) {
		return nil
	}
	return &types.DetectedPlexer{Plexer: "tmux", Handle: callerTmuxPane(env)}
}
