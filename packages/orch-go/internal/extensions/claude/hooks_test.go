package claude

import "testing"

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
			if got := EventName(tt.argument, recordOf(t, tt.payload)); got != tt.want {
				t.Fatalf("EventName = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestModelValue(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{"a model string is anthropic's", `{"model":"  claude-opus  "}`, `{"provider":"anthropic","id":"claude-opus"}`},
		{"model_id is read when model is absent", `{"model_id":"m"}`, `{"provider":"anthropic","id":"m"}`},
		{"a model object carries its provider", `{"model":{"id":"x","provider":"p"}}`, `{"provider":"p","id":"x"}`},
		{"a model object without a provider is anthropic's", `{"modelId":{"id":"x"}}`, `{"provider":"anthropic","id":"x"}`},
		{"a blank model string names none", `{"model":"   "}`, `null`},
		{"no model names none", `{}`, `null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Stringify(ModelValue(recordOf(t, tt.payload)))
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("ModelValue = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestCliEvent(t *testing.T) {
	if got := CliEvent([]string{"--debug", "Stop", "Other"}); got == nil || *got != "Stop" {
		t.Fatalf("CliEvent = %v, want Stop", got)
	}
	if got := CliEvent([]string{"--debug"}); got != nil {
		t.Fatalf("CliEvent = %q, want none", *got)
	}
}
