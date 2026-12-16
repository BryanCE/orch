package session

import (
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HarnessSessionEnvs returns every harness's session variables, in the order a caller's session is looked for.
func HarnessSessionEnvs() []sessionEnvironment {
	out := make([]sessionEnvironment, 0, len(orchd.SessionEnvs))
	for _, env := range orchd.SessionEnvs {
		out = append(out, sessionEnvironment{ID: types.AdapterId(env.Harness), Marker: orchd.NonEmpty(env.Marker), SessionID: orchd.NonEmpty(env.SessionID), SessionPID: orchd.NonEmpty(env.SessionPID)})
	}
	return out
}

// CallerSession returns the harness session this process runs inside, as that harness's adapter declares it.
func CallerSession(getenv func(string) string) *orchd.CallerSession {
	for _, env := range orchd.SessionEnvs {
		if env.Marker == "" || getenv(env.Marker) == "" {
			continue
		}
		var sessionID orchd.Optional[string]
		if env.SessionID != "" {
			sessionID = orchd.NonEmpty(getenv(env.SessionID))
		}
		var pid orchd.Optional[int64]
		if env.SessionPID != "" {
			raw := getenv(env.SessionPID)
			if raw != "" && decimal(raw) {
				value, err := strconv.ParseInt(raw, 10, 64)
				if err == nil && value > 0 {
					pid = orchd.Some(value)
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

type sessionEnvironment struct {
	ID         types.AdapterId        `json:"id"`
	Marker     orchd.Optional[string] `json:"marker,omitzero"`
	SessionID  orchd.Optional[string] `json:"sessionId,omitzero"`
	SessionPID orchd.Optional[string] `json:"sessionPid,omitzero"`
}

func decimal(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return value != ""
}
