package backends

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PaneHudProvider provides the pane state a backend HUD reports.
type PaneHudProvider interface {
	PaneHandle(ctx context.Context, records types.AgentRecords, id *string) *string
	HudActive(ctx context.Context, records types.AgentRecords, id *string) bool
	CreatePaneStatusReporter(ctx context.Context, records types.AgentRecords, id *string, paneID *string) func(snapshot types.PaneStatusSnapshot)
}

// ResolveHudPane is the handle of an agent's pane under the selected plexer.
func ResolveHudPane(ctx context.Context, records types.AgentRecords, id *string, plexer types.BackendId) *string {
	return ResolvePaneHandle(ctx, records, id, plexer)
}

// IsHudPaneActive reports whether an agent has a pane under the selected plexer.
func IsHudPaneActive(ctx context.Context, records types.AgentRecords, id *string, plexer types.BackendId) bool {
	return HasPaneHandle(ctx, records, id, plexer)
}

// HudPaneRoleSet holds the pane handle and HUD-active roles for one plexer.
type HudPaneRoleSet struct {
	plexer types.BackendId
}

// HudPaneRoles builds the pane handle and HUD-active roles for a plexer.
func HudPaneRoles(plexer types.BackendId) HudPaneRoleSet {
	return HudPaneRoleSet{plexer: plexer}
}

// PaneHandle returns the agent's pane handle under this role set's plexer.
func (roles HudPaneRoleSet) PaneHandle(ctx context.Context, records types.AgentRecords, id *string) *string {
	return ResolveHudPane(ctx, records, id, roles.plexer)
}

// HudActive reports whether the agent has a pane under this role set's plexer.
func (roles HudPaneRoleSet) HudActive(ctx context.Context, records types.AgentRecords, id *string) bool {
	return IsHudPaneActive(ctx, records, id, roles.plexer)
}
