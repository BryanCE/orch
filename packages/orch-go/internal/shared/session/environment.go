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

// IsBlockedSignal reports whether value is a blocked signal.
func IsBlockedSignal(value any) bool {
	m, ok := value.(map[string]any)
	if !ok {
		return false
	}
	if _, ok := m["active"].(bool); !ok {
		return false
	}
	v, exists := m["label"]
	if exists && v != nil {
		_, ok = v.(string)
		if !ok {
			return false
		}
	}
	return true
}

func validEnvironmentRoles(value any) (EnvironmentRoles, bool) {
	m, ok := value.(map[string]any)
	if !ok {
		return EnvironmentRoles{}, false
	}
	labels, ok := m["labels"].(bool)
	if !ok {
		return EnvironmentRoles{}, false
	}
	v, exists := m["blockedEvent"]
	if !exists {
		return EnvironmentRoles{}, false
	}
	if v == nil {
		return EnvironmentRoles{Labels: labels}, true
	}
	s, ok := v.(string)
	if !ok {
		return EnvironmentRoles{}, false
	}
	return EnvironmentRoles{Labels: labels, BlockedEvent: &s}, true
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
	var parsed any
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		return EnvironmentRoles{}
	}
	roles, ok := validEnvironmentRoles(parsed)
	if !ok {
		return EnvironmentRoles{}
	}
	return roles
}
