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

func LaunchCredentialValue(getenv func(string) string) (*string, error) {
	launch := ReadLaunchCredential(getenv)
	switch launch.Kind {
	case LaunchAbsent:
		return nil, nil
	case LaunchOK:
		id := string(launch.ID)
		return &id, nil
	case LaunchMalformed:
		value, _ := json.Marshal(launch.Value)
		return nil, fmt.Errorf("%s is set but is not an agent id: %s", orchd.LaunchEnv, value)
	default:
		return nil, fmt.Errorf("Unhandled launch credential kind: %s", launch.Kind)
	}
}
