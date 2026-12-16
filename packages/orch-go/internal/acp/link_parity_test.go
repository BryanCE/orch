package acp_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type linkParityResult struct {
	SessionID types.SessionId      `json:"sessionId"`
	Takes     []types.BridgeAction `json:"takes"`
	Written   []string             `json:"written"`
	Events    []string             `json:"events"`
}

func TestAcpLinkParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/acp/link.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "openAcpLink":
				events := newLinkEvents()
				agent, link := openTestLink(t, newAgentConfig(), events)
				var delivery orchd.BridgeDelivery
				if err := json.Unmarshal([]byte(`{"id":"d1","message":{"action":"answer","text":"","questionId":"nope","optionId":"x"}}`), &delivery); err != nil {
					t.Fatalf("decode delivery: %v", err)
				}
				link.Link.Push(delivery)
				link.Link.Close()
				<-link.Session.Ended()
				agent.mu.Lock()
				var methods []string
				for _, line := range agent.lines {
					if line.Method != "" {
						methods = append(methods, line.Method)
					}
				}
				agent.mu.Unlock()
				events.mu.Lock()
				var errors []string
				for _, event := range events.calls {
					if len(event) >= len("error ") && event[:len("error ")] == "error " {
						errors = append(errors, event[len("error "):])
					}
				}
				events.mu.Unlock()
				got := linkParityResult{
					SessionID: types.SessionId(link.Session.SessionID()),
					Takes:     link.Link.Takes(),
					Written:   methods,
					Events:    errors,
				}
				parity.Same(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
