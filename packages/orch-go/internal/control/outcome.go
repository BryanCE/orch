package control

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var outcomesMu sync.Mutex
var outcomesPending = map[string]chan types.ControlOutcomeReport{}

// SettleControlOutcome hands an agent's report to whoever is waiting on it.
func SettleControlOutcome(report types.ControlOutcomeReport) {
	outcomesMu.Lock()
	waiter := outcomesPending[report.ID]
	outcomesMu.Unlock()
	if waiter != nil {
		select {
		case waiter <- report:
		default:
		}
	}
}

// AwaitControlOutcome blocks until the agent reports the outcome of control command id, then throws on failure.
func AwaitControlOutcome(ctx context.Context, id string, timeoutMs float64) (types.ControlOutcomeReport, error) {
	waiter := make(chan types.ControlOutcomeReport, 1)
	outcomesMu.Lock()
	outcomesPending[id] = waiter
	outcomesMu.Unlock()
	defer func() {
		outcomesMu.Lock()
		if outcomesPending[id] == waiter {
			delete(outcomesPending, id)
		}
		outcomesMu.Unlock()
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
