package tmux

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// InsideTmux reports whether env marks the caller as inside tmux.
func InsideTmux(env map[string]string) bool { return env["TMUX"] != "" }

// CallerTmuxPane returns the caller's tmux pane, if set.
func CallerTmuxPane(env map[string]string) orchd.Optional[string] {
	pane, ok := env["TMUX_PANE"]
	return orchd.Maybe(pane, ok)
}

// DetectTmux reports the tmux containing the caller, if any.
func DetectTmux(env map[string]string) *types.DetectedPlexer {
	if !InsideTmux(env) {
		return nil
	}
	return &types.DetectedPlexer{Plexer: "tmux", Handle: CallerTmuxPane(env)}
}
