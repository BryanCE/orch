package control

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SettleControlOutcome hands an agent's report to whoever is waiting on it.
func (prompts *Prompts) SettleControlOutcome(report types.ControlOutcomeReport) {
	prompts.mu.Lock()
	waiter := prompts.outcomesPending[report.ID]
	prompts.mu.Unlock()
	if waiter != nil {
		select {
		case waiter <- report:
		default:
		}
	}
}

// AwaitControlOutcome blocks until the agent reports the outcome of control command id, then throws on failure.
func (prompts *Prompts) AwaitControlOutcome(ctx context.Context, id string, timeoutMs float64) (types.ControlOutcomeReport, error) {
	waiter := make(chan types.ControlOutcomeReport, 1)
	prompts.mu.Lock()
	prompts.outcomesPending[id] = waiter
	prompts.mu.Unlock()
	defer func() {
		prompts.mu.Lock()
		if prompts.outcomesPending[id] == waiter {
			delete(prompts.outcomesPending, id)
		}
		prompts.mu.Unlock()
	}()
	timer := time.NewTimer(time.Duration(timeoutMs * float64(time.Millisecond)))
	defer timer.Stop()
	select {
	case report := <-waiter:
		if report.Error != nil {
			return report, fmt.Errorf("%s", *report.Error)
		}
		return report, nil
	case <-timer.C:
		return types.ControlOutcomeReport{}, fmt.Errorf("agent took the model command but reported no outcome within %gms", timeoutMs)
	case <-ctx.Done():
		return types.ControlOutcomeReport{}, ctx.Err()
	}
}
