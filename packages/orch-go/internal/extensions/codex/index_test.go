package codex

import (
	"reflect"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestNotifySessionPath(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want orchd.Optional[string]
	}{
		{name: "unset", env: map[string]string{}},
		{name: "blank", env: map[string]string{"ORCH_AGENT_LOG": "   "}},
		{name: "trimmed", env: map[string]string{"ORCH_AGENT_LOG": " /logs/a.jsonl "}, want: orchd.Some("/logs/a.jsonl")},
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
		output      orchd.Optional[string]
		sessionPath orchd.Optional[string]
		finishedAt  int64
		want        notifyReport
	}{
		{
			name:       "no output reports done with no text",
			finishedAt: 5,
			want: notifyReport{Status: NotifyStatus{
				State:      orchd.AgentStateDone,
				Project:    "/repo",
				FinishedAt: 5,
			}},
		},
		{
			name:        "turn completion carries the trimmed final text and the log path",
			output:      orchd.Some(`{"type":"agent-turn-complete","last-assistant-message":"  all done  "}`),
			sessionPath: orchd.Some("/logs/a.jsonl"),
			finishedAt:  9,
			want: notifyReport{
				Status: NotifyStatus{
					State:       orchd.AgentStateDone,
					LastText:    orchd.Some("all done"),
					SessionPath: orchd.Some("/logs/a.jsonl"),
					Project:     "/repo",
					FinishedAt:  9,
				},
				Result: &NotifyResult{Text: "all done", SessionPath: orchd.Some("/logs/a.jsonl"), FinishedAt: 9},
			},
		},
		{
			name:       "permission request reports blocked with no result",
			output:     orchd.Some(`{"type":"PermissionRequest"}`),
			finishedAt: 7,
			want: notifyReport{Status: NotifyStatus{
				State:      orchd.AgentStateBlocked,
				Project:    "/repo",
				FinishedAt: 7,
			}},
		},
		{
			name:       "long final text is truncated in the status and kept whole in the result",
			output:     orchd.Some(`{"type":"agent-turn-complete","last-assistant-message":"` + longText + `"}`),
			finishedAt: 11,
			want: notifyReport{
				Status: NotifyStatus{
					State:      orchd.AgentStateDone,
					LastText:   orchd.Some(strings.Repeat("a", 397) + "..."),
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
