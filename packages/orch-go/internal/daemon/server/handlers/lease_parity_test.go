package handlers_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestReapCandidatesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/lease.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "reapCandidates":
				var rows []orchd.ReapCandidate
				if err := json.Unmarshal(call.Args[0], &rows); err != nil {
					t.Fatalf("decode candidate inputs: %v", err)
				}
				got, err := handlers.ReapCandidates(rows)
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				parity.Same(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
