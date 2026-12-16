package claude_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestEventName(t *testing.T) {
	tests := []struct {
		name     string
		argument *string
		payload  string
		want     string
	}{
		{"the argument names the event", pointerTo("PreToolUse"), `{}`, "pretooluse"},
		{"the payload names it when no argument does", nil, `{"hook_event_name":"Stop"}`, "stop"},
		{"non-letters are stripped", pointerTo("Stop-Hook_1"), `{}`, "stophook"},
		{"an empty argument is the event", pointerTo(""), `{"hook_event_name":"Stop"}`, ""},
		{"no name at all is empty", nil, `{}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claude.EventName(tt.argument, payloadFrom(t, tt.payload)); got != tt.want {
				t.Fatalf("EventName = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestModelOf(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    *orchd.ModelRef
	}{
		{"a model string is anthropic's", `{"model":"  claude-opus  "}`, &orchd.ModelRef{Provider: "anthropic", Id: "claude-opus"}},
		{"model_id is read when model is absent", `{"model_id":"m"}`, &orchd.ModelRef{Provider: "anthropic", Id: "m"}},
		{"a model object carries its provider", `{"model":{"id":"x","provider":"p"}}`, &orchd.ModelRef{Provider: "p", Id: "x"}},
		{"a model object without a provider is anthropic's", `{"modelId":{"id":"x"}}`, &orchd.ModelRef{Provider: "anthropic", Id: "x"}},
		{"a blank model string names none", `{"model":"   "}`, nil},
		{"no model names none", `{}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := payloadFrom(t, tt.payload).Model()
			if (got == nil) != (tt.want == nil) || got != nil && *got != *tt.want {
				t.Fatalf("model = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCliEvent(t *testing.T) {
	if got := claude.CliEvent([]string{"--debug", "Stop", "Other"}); got == nil || *got != "Stop" {
		t.Fatalf("CliEvent = %v, want Stop", got)
	}
	if got := claude.CliEvent([]string{"--debug"}); got != nil {
		t.Fatalf("CliEvent = %q, want none", *got)
	}
}
