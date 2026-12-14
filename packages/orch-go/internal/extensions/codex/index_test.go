package codex

import (
	"reflect"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// stringPointer returns a pointer to value, for expected fields that are optional.
func stringPointer(value string) *string {
	return &value
}

func TestNotifySessionPath(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want *string
	}{
		{name: "unset", env: map[string]string{}, want: nil},
		{name: "blank", env: map[string]string{"ORCH_AGENT_LOG": "   "}, want: nil},
		{name: "trimmed", env: map[string]string{"ORCH_AGENT_LOG": " /logs/a.jsonl "}, want: stringPointer("/logs/a.jsonl")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			getenv := func(key string) string { return tc.env[key] }
			got := NotifySessionPath(getenv)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("NotifySessionPath() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNotifyReports(t *testing.T) {
	longText := strings.Repeat("a", 500)
	cases := []struct {
		name        string
		output      *string
		sessionPath *string
		finishedAt  int64
		want        NotifyReport
	}{
		{
			name:       "no output reports done with no text",
			output:     nil,
			finishedAt: 5,
			want: NotifyReport{Status: NotifyStatus{
				State:      orchd.AgentStateDone,
				Project:    "/repo",
				FinishedAt: 5,
			}},
		},
		{
			name:        "turn completion carries the trimmed final text and the log path",
			output:      stringPointer(`{"type":"agent-turn-complete","last-assistant-message":"  all done  "}`),
			sessionPath: stringPointer("/logs/a.jsonl"),
			finishedAt:  9,
			want: NotifyReport{
				Status: NotifyStatus{
					State:       orchd.AgentStateDone,
					LastText:    stringPointer("all done"),
					SessionPath: stringPointer("/logs/a.jsonl"),
					Project:     "/repo",
					FinishedAt:  9,
				},
				Result: &NotifyResult{Text: "all done", SessionPath: stringPointer("/logs/a.jsonl"), FinishedAt: 9},
			},
		},
		{
			name:       "permission request reports blocked with no result",
			output:     stringPointer(`{"type":"PermissionRequest"}`),
			finishedAt: 7,
			want: NotifyReport{Status: NotifyStatus{
				State:      orchd.AgentStateBlocked,
				Project:    "/repo",
				FinishedAt: 7,
			}},
		},
		{
			name:       "long final text is truncated in the status and kept whole in the result",
			output:     stringPointer(`{"type":"agent-turn-complete","last-assistant-message":"` + longText + `"}`),
			finishedAt: 11,
			want: NotifyReport{
				Status: NotifyStatus{
					State:      orchd.AgentStateDone,
					LastText:   stringPointer(strings.Repeat("a", 397) + "..."),
					Project:    "/repo",
					FinishedAt: 11,
				},
				Result: &NotifyResult{Text: longText, FinishedAt: 11},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NotifyReports(tc.output, tc.sessionPath, "/repo", tc.finishedAt, 400)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("NotifyReports() = %#v, want %#v", got, tc.want)
			}
		})
	}
}
