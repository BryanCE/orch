package claude

import (
	"encoding/json"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// transcriptUsageTotals are a session's token totals and the number of model calls it made. It is the
// TypeScript TranscriptUsage interface; the function that returns it is TranscriptUsage.
type transcriptUsageTotals struct {
	Tokens orchd.ReportedTokens `json:"tokens"`
	Turns  int                  `json:"turns"`
}

// tokenCount is a token count, or zero when the field holds no number.
type tokenCount float64

// UnmarshalJSON reads a number, and reads any other JSON value as zero. A number JSON cannot hold is an error.
func (c *tokenCount) UnmarshalJSON(data []byte) error {
	*c = 0
	if len(data) == 0 || (data[0] != '-' && (data[0] < '0' || data[0] > '9')) {
		return nil
	}
	number, err := strconv.ParseFloat(string(data), 64)
	*c = tokenCount(number)
	return err
}

// transcriptLine is the part of one Claude transcript line that carries a model call's usage.
type transcriptLine struct {
	Type    string `json:"type"`
	Message *struct {
		ID    types.Null[string] `json:"id"`
		Usage *struct {
			Input      tokenCount `json:"input_tokens"`
			Output     tokenCount `json:"output_tokens"`
			CacheRead  tokenCount `json:"cache_read_input_tokens"`
			CacheWrite tokenCount `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

// TranscriptUsage returns a session's totals from its raw Claude transcript, or nil when no line carries usage.
// A message counts once, by id, with the figures of its last line.
func TranscriptUsage(raw orchd.Optional[string]) *transcriptUsageTotals {
	if js.Trim(raw.Value) == "" {
		return nil
	}
	messages := map[string]orchd.ReportedTokens{}
	shared.VisitJsonlLines(raw.Value, func(line []byte) {
		if id, tokens, ok := messageUsage(line); ok {
			messages[id] = tokens
		}
	})
	if len(messages) == 0 {
		return nil
	}
	total := orchd.ReportedTokens{}
	for _, tokens := range messages {
		total.Input += tokens.Input
		total.Output += tokens.Output
		total.CacheRead += tokens.CacheRead
		total.CacheWrite += tokens.CacheWrite
	}
	return &transcriptUsageTotals{Tokens: total, Turns: len(messages)}
}

// messageUsage reads one transcript line: the id and token counts of an assistant message that carries usage.
func messageUsage(line []byte) (string, orchd.ReportedTokens, bool) {
	var parsed transcriptLine
	if json.Unmarshal(line, &parsed) != nil || parsed.Type != "assistant" || parsed.Message == nil {
		return "", orchd.ReportedTokens{}, false
	}
	message := parsed.Message
	if !message.ID.Set || message.Usage == nil {
		return "", orchd.ReportedTokens{}, false
	}
	usage := message.Usage
	return message.ID.Value, orchd.ReportedTokens{
		Input:      float64(usage.Input),
		Output:     float64(usage.Output),
		CacheRead:  float64(usage.CacheRead),
		CacheWrite: float64(usage.CacheWrite),
	}, true
}
