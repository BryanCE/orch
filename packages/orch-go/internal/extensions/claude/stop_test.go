package claude_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStopWakesLater(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    bool
	}{
		{"background work in flight wakes the session later", `{"background_tasks":[{"id":"b1"}],"session_crons":[]}`, true},
		{"a session cron in flight wakes the session later", `{"background_tasks":[],"session_crons":[{"id":"c1"}]}`, true},
		{"a Stop with nothing in flight ends the run", `{"background_tasks":[],"session_crons":[]}`, false},
		{"a Stop with neither list ends the run", `{}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claude.StopWakesLater(claude.PayloadFrom(t, tt.payload)); got != tt.want {
				t.Fatalf("StopWakesLater(%s) = %v, want %v", tt.payload, got, tt.want)
			}
		})
	}
}

func TestStopParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/extensions/claude/stop.ts") {
		switch c.Fn {
		case "stopWakesLater":
			parity.Same(t, c, claude.StopWakesLater(parity.Arg[claude.HookPayload](t, c, 0)))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
