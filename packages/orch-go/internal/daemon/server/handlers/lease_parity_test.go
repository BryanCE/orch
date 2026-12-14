package handlers

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReapCandidatesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/lease.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "reapCandidates":
				var rawRows []struct {
					Id        string `json:"id"`
					Name      string `json:"name"`
					HarnessId string `json:"harnessId"`
					CreatedAt int64  `json:"createdAt"`
					Ownership struct {
						Kind   string `json:"kind"`
						Holder string `json:"holder"`
						Reason string `json:"reason"`
					} `json:"ownership"`
					ProcessLive bool `json:"processLive"`
				}
				if err := json.Unmarshal(call.Args[0], &rawRows); err != nil {
					t.Fatalf("decode candidate inputs: %v", err)
				}
				rows := make([]types.ReapCandidateInput, 0, len(rawRows))
				for _, row := range rawRows {
					input := types.ReapCandidateInput{
						Id: row.Id, Name: row.Name, HarnessId: row.HarnessId,
						CreatedAt: row.CreatedAt, ProcessLive: row.ProcessLive,
					}
					switch row.Ownership.Kind {
					case "leased":
						input.Ownership = reapOwnershipLeased{Holder: row.Ownership.Holder}
					case "unleased":
						input.Ownership = reapOwnershipUnleased{Reason: row.Ownership.Reason}
					default:
						t.Fatalf("unknown ownership kind %q", row.Ownership.Kind)
					}
					rows = append(rows, input)
				}
				got, err := ReapCandidates(rows)
				if err != nil {
					parity.Same(t, call, err)
					return
				}
				parity.Same(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
