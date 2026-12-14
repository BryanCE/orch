package claude

import (
	"math"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

// TokenCounts are the input, output, cache read and cache write tokens of a session.
type TokenCounts struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
}

// TranscriptUsageTotals are a session's token totals and the number of model calls it made. It is the
// TypeScript TranscriptUsage interface; the function that returns it is TranscriptUsage.
type TranscriptUsageTotals struct {
	Tokens TokenCounts `json:"tokens"`
	Turns  int         `json:"turns"`
}

// TranscriptUsage returns a session's totals from its raw Claude transcript, or nil when no line carries usage.
// A message counts once, by id, with the figures of its last line.
func TranscriptUsage(raw *string) *TranscriptUsageTotals {
	if raw == nil || js.Trim(*raw) == "" {
		return nil
	}
	messages := map[string]TokenCounts{}
	shared.VisitJsonlValues(*raw, func(value any) {
		if id, tokens, ok := messageUsage(value); ok {
			messages[id] = tokens
		}
	})
	if len(messages) == 0 {
		return nil
	}
	total := TokenCounts{}
	for _, tokens := range messages {
		total.Input += tokens.Input
		total.Output += tokens.Output
		total.CacheRead += tokens.CacheRead
		total.CacheWrite += tokens.CacheWrite
	}
	return &TranscriptUsageTotals{Tokens: total, Turns: len(messages)}
}

// messageUsage reads one transcript line: the id and token counts of an assistant message that carries usage.
func messageUsage(value any) (string, TokenCounts, bool) {
	line, ok := value.(map[string]any)
	if !ok || line["type"] != "assistant" {
		return "", TokenCounts{}, false
	}
	message, ok := line["message"].(map[string]any)
	if !ok {
		return "", TokenCounts{}, false
	}
	id, idOK := message["id"].(string)
	usage, usageOK := message["usage"].(map[string]any)
	if !idOK || !usageOK {
		return "", TokenCounts{}, false
	}
	return id, TokenCounts{
		Input:      count(usage["input_tokens"]),
		Output:     count(usage["output_tokens"]),
		CacheRead:  count(usage["cache_read_input_tokens"]),
		CacheWrite: count(usage["cache_creation_input_tokens"]),
	}, true
}

// count is a token count, or zero when the value is no finite number.
func count(value any) float64 {
	number, ok := value.(float64)
	if !ok || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0
	}
	return number
}
