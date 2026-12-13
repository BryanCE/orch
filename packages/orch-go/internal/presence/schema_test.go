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
			got = PRESENCE_SCHEMA
		case "STATUS_LOG_FILE":
			got = STATUS_LOG_FILE
		case "RESULTS_FILE":
			got = RESULTS_FILE
		case "OUTCOMES_FILE":
			got = OUTCOMES_FILE
		case "SCORES_FILE":
			got = SCORES_FILE
		default:
			t.Fatalf("unknown parity value %q", call.Fn)
		}
		parity.Same(t, call, got)
	}
}
