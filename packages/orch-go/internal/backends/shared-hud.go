package backends

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HudPaneRoleSet holds the pane handle and HUD-active roles for one plexer.
type HudPaneRoleSet struct {
	plexer types.BackendId
}

// HudPaneRoles builds the pane handle and HUD-active roles for a plexer.
func HudPaneRoles(plexer types.BackendId) HudPaneRoleSet {
	return HudPaneRoleSet{plexer: plexer}
}

// PaneHandle returns the agent's pane handle under this role set's plexer.
func (roles HudPaneRoleSet) PaneHandle(ctx context.Context, records *types.AgentRecords, id *string) orchd.Optional[string] {
	return ResolvePaneHandle(ctx, records, id, roles.plexer)
}

// HudActive reports whether the agent has a pane under this role set's plexer.
func (roles HudPaneRoleSet) HudActive(ctx context.Context, records *types.AgentRecords, id *string) bool {
	return hasPaneHandle(ctx, records, id, roles.plexer)
}
