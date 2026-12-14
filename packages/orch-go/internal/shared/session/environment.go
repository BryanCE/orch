package session

import (
	"encoding/json"
)

const EnvironmentEnv = "ORCH_ENVIRONMENT"

type EnvironmentRoles struct {
	Labels       bool    `json:"labels"`
	BlockedEvent *string `json:"blockedEvent"`
}
type BlockedSignal struct {
	Active bool    `json:"active"`
	Label  *string `json:"label,omitempty"`
}

// ParseBlockedSignal decodes a blocked signal; ok is false when the payload has no boolean `active` or a `label` that is not text.
func ParseBlockedSignal(raw []byte) (BlockedSignal, bool) {
	var wire struct {
		Active *bool   `json:"active"`
		Label  *string `json:"label"`
	}
	if json.Unmarshal(raw, &wire) != nil || wire.Active == nil {
		return BlockedSignal{}, false
	}
	return BlockedSignal{Active: *wire.Active, Label: wire.Label}, true
}

// validEnvironmentRoles decodes the stamp; ok is false unless `labels` is a boolean and `blockedEvent` is present as text or null.
func validEnvironmentRoles(raw []byte) (EnvironmentRoles, bool) {
	var wire struct {
		Labels       *bool           `json:"labels"`
		BlockedEvent json.RawMessage `json:"blockedEvent"`
	}
	if json.Unmarshal(raw, &wire) != nil || wire.Labels == nil || len(wire.BlockedEvent) == 0 {
		return EnvironmentRoles{}, false
	}
	var event *string
	if json.Unmarshal(wire.BlockedEvent, &event) != nil {
		return EnvironmentRoles{}, false
	}
	return EnvironmentRoles{Labels: *wire.Labels, BlockedEvent: event}, true
}

// EnvironmentStamp returns the launch-env entry a backend stamps so the agent it spawns can read back what its environment composes.
func EnvironmentStamp(environment EnvironmentRoles) map[string]string {
	b, _ := json.Marshal(environment)
	return map[string]string{EnvironmentEnv: string(b)}
}

// AgentEnvironment returns the roles orch stamped at spawn. An unstamped process composes nothing.
func AgentEnvironment(getenv func(string) string) EnvironmentRoles {
	raw := getenv(EnvironmentEnv)
	if raw == "" {
		return EnvironmentRoles{}
	}
	roles, _ := validEnvironmentRoles([]byte(raw))
	return roles
}
