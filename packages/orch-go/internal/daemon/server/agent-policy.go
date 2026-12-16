package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// storedHeaderContext reports what a worker header says about an agent that only the store knows.
func storedHeaderContext(ctx context.Context, agentID types.AgentId, db *store.Store) (types.WorkerHeaderContext, error) {
	readOnly, err := db.ReadOnlyOf(ctx, agentID)
	if err != nil {
		return types.WorkerHeaderContext{}, err
	}
	return types.WorkerHeaderContext{ReadOnly: readOnly}, nil
}
