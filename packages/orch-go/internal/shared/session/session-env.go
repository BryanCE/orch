package session

import (
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// HarnessSessionEnvs returns every harness's session variables, in the order a caller's session is looked for.
func HarnessSessionEnvs() []SessionEnvironment {
	out := make([]SessionEnvironment, 0, len(orchd.SessionEnvs))
	for _, env := range orchd.SessionEnvs {
		out = append(out, SessionEnvironment{ID: env.Harness, Marker: nonempty(env.Marker), SessionID: nonempty(env.SessionID), SessionPID: nonempty(env.SessionPID)})
	}
	return out
}

// CallerSession returns the harness session this process runs inside, as that harness's adapter declares it.
func CallerSession(getenv func(string) string) *orchd.CallerSession {
	for _, env := range orchd.SessionEnvs {
		if env.Marker == "" || getenv(env.Marker) == "" {
			continue
		}
		var sessionID *string
		if env.SessionID != "" {
			sessionID = optionalString(getenv(env.SessionID))
		}
		var pid *int64
		if env.SessionPID != "" {
			raw := getenv(env.SessionPID)
			if raw != "" && decimal(raw) {
				value, err := strconv.ParseInt(raw, 10, 64)
				if err == nil && value > 0 {
					pid = &value
				}
			}
		}
		return &orchd.CallerSession{HarnessId: env.Harness, SessionId: sessionID, Pid: pid}
	}
	return nil
}

// ShimEnvVars is the complete --allow-env list for a shim: orch's own vars plus every harness's.
var ShimEnvVars = shimEnvVars()

func shimEnvVars() []string {
	vars := []string{orchd.LaunchEnv, "ORCH_ENVIRONMENT", "ORCH_DIR", "ORCH_AGENT_LOG", "ORCH_PROJECT", "HOME", "USERPROFILE"}
	seen := make(map[string]struct{}, len(vars))
	for _, name := range vars {
		seen[name] = struct{}{}
	}
	for _, env := range orchd.SessionEnvs {
		for _, name := range []string{env.Marker, env.SessionID, env.SessionPID} {
			if name == "" {
				continue
			}
			if _, ok := seen[name]; !ok {
				vars = append(vars, name)
				seen[name] = struct{}{}
			}
		}
	}
	return vars
}

type SessionEnvironment struct {
	ID         string  `json:"id"`
	Marker     *string `json:"marker,omitempty"`
	SessionID  *string `json:"sessionId,omitempty"`
	SessionPID *string `json:"sessionPid,omitempty"`
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func nonempty(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func decimal(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return value != ""
}
