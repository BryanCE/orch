package backends

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ResolvePaneHandle is the handle of the pane an agent sits in on this machine, under backendID.
// An agent on another host has no pane here.
func ResolvePaneHandle(ctx context.Context, records types.AgentRecords, id *string, backendID types.BackendId) *string {
	if id == nil || !shared.IsAgentId(*id) {
		return nil
	}
	return records.PaneHandle(ctx, *id, backendID)
}

// HasPaneHandle reports whether ResolvePaneHandle finds a pane handle.
func HasPaneHandle(ctx context.Context, records types.AgentRecords, id *string, backendID types.BackendId) bool {
	return ResolvePaneHandle(ctx, records, id, backendID) != nil
}
