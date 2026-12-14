package testenv_test

import (
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/testenv"
)

func TestIsolatedDropsEveryCallerVariable(t *testing.T) {
	environ := []string{"HOME=/home/a", "HERDR_ENV=1", "HERDR_PANE_ID=w1:p2", "TMUX=/tmp/tmux", "TMUX_PANE=%1", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=s", "PI_CODING_AGENT=1", "ORCH_AGENT_ID=abc", "PATH=/bin", "HERDRX=kept"}
	want := []string{"HOME=/home/a", "PATH=/bin", "HERDRX=kept"}
	if got := testenv.Isolated(environ); !slices.Equal(got, want) {
		t.Fatalf("Isolated = %v, want %v", got, want)
	}
}
