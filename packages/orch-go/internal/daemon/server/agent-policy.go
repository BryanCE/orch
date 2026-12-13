package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// StoredHeaderContext reports what a worker header says about an agent that only the store knows.
func StoredHeaderContext(ctx context.Context, directory types.OrchDir, agentID string, db *store.Store) (types.WorkerHeaderContext, error) {
	readOnly, err := db.ReadOnlyOf(ctx, agentID)
	if err != nil {
		return types.WorkerHeaderContext{}, err
	}
	if readOnly == nil {
		return types.WorkerHeaderContext{}, nil
	}
	return types.WorkerHeaderContext{ReadOnly: &types.ReadOnly{Out: readOnly.Out}}, nil
}
