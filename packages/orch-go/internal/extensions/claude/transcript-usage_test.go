package claude_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// assistantLine is one transcript line of an assistant message with the given id and usage object.
func assistantLine(id, usage string) string {
	return fmt.Sprintf(`{"type":"assistant","message":{"id":%q,"role":"assistant","usage":%s}}`, id, usage)
}

func TestTranscriptUsage(t *testing.T) {
	tests := []struct {
		name string
		raw  orchd.Optional[string]
		want *claude.TranscriptUsageTotals
	}{
		{
			name: "each assistant message counts once, from its last line",
			raw: orchd.Some(strings.Join([]string{
				`{"type":"user","message":{"role":"user","content":"go"}}`,
				assistantLine("msg-1", `{"input_tokens":3,"output_tokens":1,"cache_read_input_tokens":100,"cache_creation_input_tokens":50}`),
				assistantLine("msg-1", `{"input_tokens":3,"output_tokens":40,"cache_read_input_tokens":100,"cache_creation_input_tokens":50}`),
				"not json",
				assistantLine("msg-2", `{"input_tokens":2,"output_tokens":10,"cache_read_input_tokens":150,"cache_creation_input_tokens":0}`),
			}, "\n")),
			want: &claude.TranscriptUsageTotals{Tokens: orchd.ReportedTokens{Input: 5, Output: 50, CacheRead: 250, CacheWrite: 50}, Turns: 2},
		},
		{
			name: "a missing count reads as zero",
			raw:  orchd.Some(assistantLine("msg-1", `{"output_tokens":4}`)),
			want: &claude.TranscriptUsageTotals{Tokens: orchd.ReportedTokens{Output: 4}, Turns: 1},
		},
		{name: "no transcript gives none"},
		{name: "an empty transcript gives none", raw: orchd.Some("")},
		{
			name: "a transcript with no usage gives none",
			raw:  orchd.Some(`{"type":"user","message":{"role":"user","content":"go"}}`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := claude.TranscriptUsage(tt.raw)
			if tt.want == nil {
				if got != nil {
					t.Fatalf("TranscriptUsage = %+v, want none", *got)
				}
				return
			}
			if got == nil || *got != *tt.want {
				t.Fatalf("TranscriptUsage = %+v, want %+v", got, *tt.want)
			}
		})
	}
}

func TestTranscriptUsageParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/extensions/claude/transcript-usage.ts") {
		switch c.Fn {
		case "transcriptUsage":
			var raw orchd.Optional[string]
			if len(c.Args) > 0 {
				raw = parity.Arg[orchd.Optional[string]](t, c, 0)
			}
			parity.Same(t, c, claude.TranscriptUsage(raw))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
