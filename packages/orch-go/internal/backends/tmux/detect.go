package tmux

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// InsideTmux reports whether env marks the caller as inside tmux.
func InsideTmux(env map[string]string) bool { return env["TMUX"] != "" }

// CallerTmuxPane returns the caller's tmux pane, if set.
func CallerTmuxPane(env map[string]string) *string {
	pane, ok := env["TMUX_PANE"]
	if !ok {
		return nil
	}
	return &pane
}

// DetectTmux reports the tmux containing the caller, if any.
func DetectTmux(env map[string]string) *types.DetectedPlexer {
	if !InsideTmux(env) {
		return nil
	}
	return &types.DetectedPlexer{Plexer: "tmux", Handle: CallerTmuxPane(env)}
}
