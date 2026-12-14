package presence

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// storeRecords keeps the agent records in orchd's store.
type storeRecords struct {
	db func() *store.Store
}

// AgentRecords is the agent records a backend reads and writes, kept in the store db answers with.
func AgentRecords(db func() *store.Store) types.AgentRecords {
	return storeRecords{db: db}
}

func (r storeRecords) Read(ctx context.Context, agentID string, request types.CaptureRequest) (types.CapturedOutput, error) {
	return captureRole{db: r.db()}.Read(ctx, agentID, request)
}

func (r storeRecords) RegisterSpawned(ctx context.Context, input types.SpawnRegistration) error {
	_, err := registration.RegisterSpawnedAgent(ctx, r.db(), input)
	return err
}

func (r storeRecords) RecordRelaunch(ctx context.Context, key string, process types.ProcessInstance, handle string) error {
	db := r.db()
	agent, err := processplace.PlaceHere(ctx, db, key)
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	if err := db.RecordProcess(ctx, agent, now, process); err != nil {
		return err
	}
	return db.SetHandle(ctx, agent, now, handle)
}

func (r storeRecords) RecordedHandle(ctx context.Context, agent types.HereAgent) (*string, error) {
	pane, err := r.db().PaneOf(ctx, agent)
	if err != nil {
		return nil, err
	}
	return pane.Handle, nil
}

func (r storeRecords) PaneHandle(ctx context.Context, id string, backend types.BackendId) *string {
	pane, err := processplace.HerePane(ctx, r.db(), id, nil)
	if err != nil || pane == nil || pane.Plexer == nil || *pane.Plexer != string(backend) {
		return nil
	}
	return pane.Handle
}

func (r storeRecords) StatusState(ctx context.Context, key string) (*string, error) {
	row, err := r.db().SelectAgentStatus(ctx, key)
	if err != nil || row == nil {
		return nil, err
	}
	return &row.State, nil
}
