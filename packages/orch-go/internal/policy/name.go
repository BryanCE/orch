package policy

import (
	"fmt"
	"regexp"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var agentNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// AssertValidAgentName rejects names that do not match orch's agent-name pattern.
func AssertValidAgentName(name string) error {
	if !agentNamePattern.MatchString(name) {
		return fmt.Errorf(`invalid agent name %q: must match ^[a-z][a-z0-9_-]{0,31}$`, name)
	}
	return nil
}

// AssertNameFree refuses a name a live agent in the same space already answers to.
func AssertNameFree(views map[string]orchd.AgentView, presence map[string]*orchd.PresenceEntry, name string, space orchd.Optional[string]) error {
	if err := AssertValidAgentName(name); err != nil {
		return err
	}
	for _, view := range views {
		if view.Name != name || !shared.SameSpace(view.Environment.Space, space) || !types.NotDead(presence[view.Id]) {
			continue
		}
		return fmt.Errorf(`name %q is already live as %s; close it or pick another name`, name, view.Id)
	}
	return nil
}
