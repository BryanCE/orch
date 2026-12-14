// Package agentstate provides orch's agent-state predicates and conversion.
package agentstate

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// IsTurnState reports whether a state is one inside a turn.
func IsTurnState(state orchd.AgentState) bool {
	switch state {
	case orchd.AgentStateWorking, orchd.AgentStateWaiting, orchd.AgentStateBlocked:
		return true
	case orchd.AgentStateAborted, orchd.AgentStateAsking, orchd.AgentStateDone, orchd.AgentStateError, orchd.AgentStateExited, orchd.AgentStateIdle, orchd.AgentStateUnknown:
		return false
	default:
		return false
	}
}

// IsRunEndState reports whether a state is one a run ends in.
func IsRunEndState(state orchd.AgentState) bool {
	switch state {
	case orchd.AgentStateDone, orchd.AgentStateError, orchd.AgentStateAborted, orchd.AgentStateExited:
		return true
	case orchd.AgentStateAsking, orchd.AgentStateBlocked, orchd.AgentStateIdle, orchd.AgentStateUnknown, orchd.AgentStateWaiting, orchd.AgentStateWorking:
		return false
	default:
		return false
	}
}

// IsAgentState reports whether a state is one of orch's declared agent states.
func IsAgentState(state orchd.AgentState) bool { return state.Valid() }

// ParseAgentState returns the declared state a text names, or `unknown`.
func ParseAgentState(text string) orchd.AgentState {
	return AgentStateFrom(orchd.AgentState(text))
}

// AgentStateFrom returns the state when it is a declared one, or `unknown`.
func AgentStateFrom(state orchd.AgentState) orchd.AgentState {
	if state.Valid() {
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
