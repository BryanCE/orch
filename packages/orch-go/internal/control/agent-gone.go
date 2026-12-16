// Package control defines errors for control delivery failures.
package control

import (
	"errors"
	"fmt"
)

// AgentGoneError reports that the agent a write addressed no longer exists.
type AgentGoneError struct {
	Target string `json:"target"`
	Reason string `json:"-"`
}

// NewAgentGoneError creates the error for an agent that no longer exists.
func NewAgentGoneError(target, reason string) *AgentGoneError {
	return &AgentGoneError{Target: target, Reason: reason}
}

// Error describes the failed delivery.
func (err *AgentGoneError) Error() string {
	return fmt.Sprintf("cannot reach %s: %s", err.Target, err.Reason)
}

// IsAgentGone reports whether error is an AgentGoneError.
func IsAgentGone(errorValue error) bool {
	var gone *AgentGoneError
	return errors.As(errorValue, &gone)
}
