// Package launch handles agent launch identity credentials.
package launch

import (
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type launchCredentialKind string

const (
	LaunchAbsent    launchCredentialKind = "absent"
	LaunchMalformed launchCredentialKind = "malformed"
	LaunchOK        launchCredentialKind = "ok"
)

// LaunchCredential is the credential supplied to an agent at launch.
type LaunchCredential struct {
	Kind  launchCredentialKind `json:"kind"`
	Value string               `json:"value,omitempty"`
	ID    types.AgentId        `json:"id,omitempty"`
}

func ReadLaunchCredential(getenv func(string) string) LaunchCredential {
	value := getenv(orchd.LaunchEnv)
	if value == "" {
		return LaunchCredential{Kind: LaunchAbsent}
	}
	if shared.IsAgentId(value) {
		return LaunchCredential{Kind: LaunchOK, ID: types.AgentId(value)}
	}
	return LaunchCredential{Kind: LaunchMalformed, Value: value}
}

func LaunchCredentialValue(getenv func(string) string) (orchd.Optional[string], error) {
	launch := ReadLaunchCredential(getenv)
	switch launch.Kind {
	case LaunchAbsent:
		return orchd.Optional[string]{}, nil
	case LaunchOK:
		return orchd.Some(string(launch.ID)), nil
	case LaunchMalformed:
		value, _ := json.Marshal(launch.Value)
		return orchd.Optional[string]{}, fmt.Errorf("%s is set but is not an agent id: %s", orchd.LaunchEnv, value)
	default:
		return orchd.Optional[string]{}, fmt.Errorf("Unhandled launch credential kind: %s", launch.Kind)
	}
}
