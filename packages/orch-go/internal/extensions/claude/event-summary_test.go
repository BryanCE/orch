package claude_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEventSummary(t *testing.T) {
	tests := []struct {
		name     string
		event    *claude.Record
		maxChars int
		want     string
	}{
		{
			name:     "names each text, number and boolean field, then the fields one level beneath",
			event:    claude.RecordOf(t, `{"tool_name":"Bash","tool_input":{"command":"bun check","timeout":5,"env":{"A":"1"}},"blocked":false,"tags":["a"]}`),
			maxChars: 200,
			want:     "tool_name=Bash blocked=false tool_input.command=bun check tool_input.timeout=5",
		},
		{
			name:     "leaves out what every hook payload of the session repeats",
			event:    claude.RecordOf(t, `{"session_id":"s","transcript_path":"/t","cwd":"/w","hook_event_name":"Stop","permission_mode":"default","stop_hook_active":true}`),
			maxChars: 200,
			want:     "stop_hook_active=true",
		},
		{
			name:     "is cut at the length asked for",
			event:    claude.RecordOf(t, `{"text":"abcdefghij"}`),
			maxChars: 8,
			want:     "text=...",
		},
		{name: "is empty for no event", event: nil, maxChars: 50, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claude.EventSummary(tt.event, tt.maxChars); got != tt.want {
				t.Fatalf("EventSummary = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEventSummaryParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/extensions/claude/event-summary.ts") {
		switch c.Fn {
		case "eventSummary":
			var event *claude.Record
			maxCharsIndex := 1
			if len(c.Args) == 1 {
				maxCharsIndex = 0
			} else {
				event, _ = claude.RecordFromJSON(parity.Arg[json.RawMessage](t, c, 0))
			}
			parity.Same(t, c, claude.EventSummary(event, int(parity.Arg[float64](t, c, maxCharsIndex))))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
