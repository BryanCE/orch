// Package agentstate provides orch's agent-state predicates and conversion.
package agentstate

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// IsTurnState reports whether a state is one inside a turn.
func IsTurnState(value any) bool {
	state, ok := agentState(value)
	if !ok {
		return false
	}
	switch state {
	case orchd.AgentStateWorking, orchd.AgentStateWaiting, orchd.AgentStateBlocked:
		return true
	default:
		return false
	}
}

// IsRunEndState reports whether a state is one a run ends in.
func IsRunEndState(value any) bool {
	state, ok := agentState(value)
	if !ok {
		return false
	}
	switch state {
	case orchd.AgentStateDone, orchd.AgentStateError, orchd.AgentStateAborted, orchd.AgentStateExited:
		return true
	default:
		return false
	}
}

// IsAgentState verifies that an unknown value is one of orch's declared agent states.
func IsAgentState(value any) bool {
	_, ok := agentState(value)
	return ok
}

// AgentStateFrom returns the declared state a value names, or `unknown`.
func AgentStateFrom(value any) orchd.AgentState {
	if state, ok := agentState(value); ok {
		return state
	}
	return orchd.AgentStateUnknown
}

// DisplayStatusState is a row's state, or "exited" for a row that is gone.
func DisplayStatusState(row orchd.StatusRow) string {
	if row.Exited || !row.Alive {
		return "exited"
	}
	return string(row.State)
}

func agentState(value any) (orchd.AgentState, bool) {
	text, ok := value.(string)
	if !ok {
		return "", false
	}
	state := orchd.AgentState(text)
	return state, state.Valid()
}

// AgentStates lists every agent state in declaration order.
var AgentStates = []orchd.AgentState{orchd.AgentStateIdle, orchd.AgentStateWorking, orchd.AgentStateWaiting, orchd.AgentStateBlocked, orchd.AgentStateAsking, orchd.AgentStateDone, orchd.AgentStateError, orchd.AgentStateAborted, orchd.AgentStateExited, orchd.AgentStateUnknown}
