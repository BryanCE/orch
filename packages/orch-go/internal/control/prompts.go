package control

import (
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Prompts is what orchd holds between a control command and the agent's report of it: the prompts it typed
// into an agent's input, and the callers waiting on the outcome of a control command.
type Prompts struct {
	mu              sync.Mutex
	typed           map[string][]*TypedPrompt
	outcomesPending map[string]chan types.ControlOutcomeReport
}

// NewPrompts builds an owner that holds nothing.
func NewPrompts() *Prompts {
	return &Prompts{
		typed:           map[string][]*TypedPrompt{},
		outcomesPending: map[string]chan types.ControlOutcomeReport{},
	}
}
