package presence

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSchemaParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/presence/schema.ts") {
		var got any
		switch call.Fn {
		case "PRESENCE_SCHEMA":
			got = presence_schema
		case "STATUS_LOG_FILE":
			got = status_log_file
		case "RESULTS_FILE":
			got = results_file
		case "OUTCOMES_FILE":
			got = outcomes_file
		case "SCORES_FILE":
			got = scores_file
		default:
			t.Fatalf("unknown parity value %q", call.Fn)
		}
		parity.Same(t, call, got)
	}
}
