// Package shared contains helpers shared by the CLI and orchd.
package shared

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NoOrchDriver is the driver shown when orch does not drive an agent.
const NoOrchDriver = "no orch driving it"

// DeadHolderDriver is the driver shown when orch no longer drives an agent because its holder is gone.
const DeadHolderDriver = NoOrchDriver + " (holder gone)"

// ViewLookup returns a lookup over the composed agent views.
func ViewLookup(views map[string]orchd.AgentView) func(agentID types.AgentId) (*orchd.AgentView, error) {
	return func(id types.AgentId) (*orchd.AgentView, error) {
		view, ok := views[string(id)]
		if !ok {
			return nil, nil
		}
		return &view, nil
	}
}

// LeaseFacts is what every reading of a lease needs: the composed views, and whether a holder's process runs.
type LeaseFacts struct {
	ViewOf      func(agentID types.AgentId) (*orchd.AgentView, error)
	HolderAlive func(holderID types.AgentId) (bool, error)
}
