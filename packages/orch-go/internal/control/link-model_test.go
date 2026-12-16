package control_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type linkModelEvents struct {
	applied chan string
	outcome chan orchd.ControlOutcomeBody
	err     chan error
}

func (events linkModelEvents) OnApplied(id types.DeliveryId) { events.applied <- string(id) }
func (events linkModelEvents) OnOutcome(outcome orchd.ControlOutcomeBody) {
	events.outcome <- outcome
	close(events.outcome)
}
func (events linkModelEvents) OnError(err error) { events.err <- err }
