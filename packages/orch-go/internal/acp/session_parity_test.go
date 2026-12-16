package acp_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/acp"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSessionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/acp/session.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "sessionTurn":
				config := newAgentConfig()
				config.sessionID = "test-session"
				agent, session := openTestSession(t, config, &recordingHandlers{}, acp.AcpOpenNew{Cwd: "/work/project"})
				stop, err := session.Prompt(t.Context(), "hello")
				if err != nil {
					t.Fatalf("Prompt: %v", err)
				}
				if err := session.Close(context.Background()); err != nil {
					t.Fatalf("Close: %v", err)
				}
				agent.mu.Lock()
				methods := make([]string, 0, len(agent.lines))
				for _, line := range agent.lines {
					methods = append(methods, line.Method)
				}
				agent.mu.Unlock()
				parity.Same(t, call, map[string]any{
					"sessionId": session.SessionID(),
					"stop":      stop,
					"methods":   methods,
				})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
