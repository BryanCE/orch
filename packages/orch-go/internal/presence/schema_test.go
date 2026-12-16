package presence_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSchemaParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/presence/schema.ts") {
		var got any
		switch call.Fn {
		case "PRESENCE_SCHEMA":
			got = presence.PresenceSchema
		case "STATUS_LOG_FILE":
			got = presence.StatusLogFile
		case "RESULTS_FILE":
			got = presence.ResultsFile
		case "OUTCOMES_FILE":
			got = presence.OutcomesFile
		case "SCORES_FILE":
			got = presence.ScoresFile
		default:
			t.Fatalf("unknown parity value %q", call.Fn)
		}
		parity.Same(t, call, got)
	}
}
