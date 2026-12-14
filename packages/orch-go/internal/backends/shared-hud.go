package backends

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PaneHudProvider provides the pane state a backend HUD reports.
type PaneHudProvider interface {
	PaneHandle(ctx context.Context, s *store.Store, id *string) *string
	HudActive(ctx context.Context, s *store.Store, id *string) bool
	CreatePaneStatusReporter(ctx context.Context, s *store.Store, id *string, paneID *string) func(snapshot types.PaneStatusSnapshot)
}

// ResolveHudPane is the handle of an agent's pane under the selected plexer.
func ResolveHudPane(ctx context.Context, s *store.Store, id *string, plexer types.BackendId, linked map[orchd.HostId]store.LinkedHost) *string {
	return ResolvePaneHandle(ctx, s, id, plexer, linked)
}

// IsHudPaneActive reports whether an agent has a pane under the selected plexer.
func IsHudPaneActive(ctx context.Context, s *store.Store, id *string, plexer types.BackendId, linked map[orchd.HostId]store.LinkedHost) bool {
	return HasPaneHandle(ctx, s, id, plexer, linked)
}

// HudPaneRoleSet holds the pane handle and HUD-active roles for one plexer.
type HudPaneRoleSet struct {
	plexer types.BackendId
	linked map[orchd.HostId]store.LinkedHost
}

// HudPaneRoles builds the pane handle and HUD-active roles for a plexer.
func HudPaneRoles(plexer types.BackendId, linked map[orchd.HostId]store.LinkedHost) HudPaneRoleSet {
	return HudPaneRoleSet{plexer: plexer, linked: linked}
}

// PaneHandle returns the agent's pane handle under this role set's plexer.
func (roles HudPaneRoleSet) PaneHandle(ctx context.Context, s *store.Store, id *string) *string {
	return ResolveHudPane(ctx, s, id, roles.plexer, roles.linked)
}

// HudActive reports whether the agent has a pane under this role set's plexer.
func (roles HudPaneRoleSet) HudActive(ctx context.Context, s *store.Store, id *string) bool {
	return IsHudPaneActive(ctx, s, id, roles.plexer, roles.linked)
}
