// Package identity handles agent launch identity credentials.
package identity

import (
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

type launchCredentialKind string

const (
	launchAbsent    launchCredentialKind = "absent"
	launchMalformed launchCredentialKind = "malformed"
	launchOK        launchCredentialKind = "ok"
)

// LaunchCredential is the credential supplied to an agent at launch.
type LaunchCredential struct {
	Kind  launchCredentialKind `json:"kind"`
	Value string               `json:"value,omitempty"`
	ID    string               `json:"id,omitempty"`
}

func readLaunchCredential(getenv func(string) string) LaunchCredential {
	value := getenv(orchd.LaunchEnv)
	if value == "" {
		return LaunchCredential{Kind: launchAbsent}
	}
	if shared.IsAgentId(value) {
		return LaunchCredential{Kind: launchOK, ID: value}
	}
	return LaunchCredential{Kind: launchMalformed, Value: value}
}

func launchCredential(getenv func(string) string) (*string, error) {
	launch := readLaunchCredential(getenv)
	switch launch.Kind {
	case launchAbsent:
		return nil, nil
	case launchOK:
		return &launch.ID, nil
	case launchMalformed:
		value, _ := json.Marshal(launch.Value)
		return nil, fmt.Errorf("%s is set but is not an agent id: %s", orchd.LaunchEnv, value)
	default:
		return nil, fmt.Errorf("Unhandled launch credential kind: %s", launch.Kind)
	}
}
