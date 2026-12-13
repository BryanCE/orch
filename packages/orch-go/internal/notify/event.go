// Package notify reads state from notification events.
package notify

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// Event is the part of a notification event needed to read its state.
type Event struct {
	Type     string            `json:"type"`
	NewState *orchd.AgentState `json:"newState"`
}

// EventState returns an event's new state for transitions and questions, or nil otherwise.
func EventState(event Event) *orchd.AgentState {
	switch event.Type {
	case "transition", "asking":
		return event.NewState
	default:
		return nil
	}
}
