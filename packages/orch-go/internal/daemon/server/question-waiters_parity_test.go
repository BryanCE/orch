package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestQuestionWaitersParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/question-waiters.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			waiters := NewQuestionWaiters()
			switch call.Fn {
			case "QuestionsChanged":
				agentID := parity.Arg[string](t, call, 0)
				waiters.QuestionsChanged(agentID)
				parity.Same(t, call, nil)
			case "NextQuestionChange":
				agentID := parity.Arg[string](t, call, 0)
				wait := parity.Arg[time.Duration](t, call, 1)
				parity.Same(t, call, waiters.NextQuestionChange(context.Background(), agentID, wait))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
