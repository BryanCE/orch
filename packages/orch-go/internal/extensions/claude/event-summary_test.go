package claude_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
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
			event:    recordOf(t, `{"tool_name":"Bash","tool_input":{"command":"bun check","timeout":5,"env":{"A":"1"}},"blocked":false,"tags":["a"]}`),
			maxChars: 200,
			want:     "tool_name=Bash blocked=false tool_input.command=bun check tool_input.timeout=5",
		},
		{
			name:     "leaves out what every hook payload of the session repeats",
			event:    recordOf(t, `{"session_id":"s","transcript_path":"/t","cwd":"/w","hook_event_name":"Stop","permission_mode":"default","stop_hook_active":true}`),
			maxChars: 200,
			want:     "stop_hook_active=true",
		},
		{
			name:     "is cut at the length asked for",
			event:    recordOf(t, `{"text":"abcdefghij"}`),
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
