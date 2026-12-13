// Package types holds protocol shapes not emitted as named orchd schemas.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// AgentNotice is a notice an agent sends the daemon.
type AgentNotice = orchd.AgentNotice

// BridgeNotification is a state-change payload handed to the composition root's notification sink.
type BridgeNotification struct {
	Key       string           `json:"key"`
	Agent     *string          `json:"agent"`
	Tab       *string          `json:"tab"`
	Model     *string          `json:"model"`
	OldState  orchd.AgentState `json:"oldState"`
	NewState  orchd.AgentState `json:"newState"`
	Ts        string           `json:"ts"`
	Space     *string          `json:"space,omitempty"`
	Task      *string          `json:"task,omitempty"`
	LastError *string          `json:"lastError,omitempty"`
	Cost      *float64         `json:"cost,omitempty"`
}
