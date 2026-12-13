// Package refusal contains errors for commands that refuse to proceed.
package refusal

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type CommandRefusal struct {
	Message string `json:"-"`
}

func (e CommandRefusal) Error() string { return e.Message }

// Die refuses the command with the reason a human needs.
func Die(message string) error { return CommandRefusal{Message: message} }

// AmbiguousTargetRefusal returns the one wording for a target matching multiple agents.
func AmbiguousTargetRefusal(target string, candidates []types.AmbiguousCandidate) error {
	listed := ""
	for i, c := range candidates {
		if i > 0 {
			listed += "\n"
		}
		name := c.Key
		if c.Name != nil {
			name = *c.Name
		}
		listed += fmt.Sprintf("  %s (%s)", name, c.Key)
		if c.Detail != nil && *c.Detail != "" {
			listed += fmt.Sprintf("  (%s)", *c.Detail)
		}
	}
	// JSON.stringify leaves <, > and & as they are, so the encoder must too.
	var encoded strings.Builder
	enc := json.NewEncoder(&encoded)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(target)
	return CommandRefusal{Message: fmt.Sprintf("Ambiguous target %s: it matches %d agents, so nothing was done.\n%s\nPick one and address it by its key - a key never matches two agents.", strings.TrimSuffix(encoded.String(), "\n"), len(candidates), listed)}
}

type SpawnRefusalError struct {
	Message string `json:"-"`
}

func (e SpawnRefusalError) Error() string { return e.Message }

// NewSpawnRefusalError creates a refusal for a spawn that placed nothing.
func NewSpawnRefusalError(message string) error { return SpawnRefusalError{Message: message} }
