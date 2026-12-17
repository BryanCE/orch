package presence

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// storeRecords keeps the agent records in orchd's store.
type storeRecords struct {
	db       func() *store.Store
	thisHost hosts.Here
}

// Records is the agent records a backend reads and writes, kept in the Book's store.
func (book *Book) Records() *types.AgentRecords {
	records := storeRecords{db: book.db, thisHost: book.liveness.Here()}
	return &types.AgentRecords{
		RegisterSpawned: records.registerSpawned,
		RecordRelaunch:  records.recordRelaunch,
		RecordedHandle:  records.recordedHandle,
		PaneHandle:      records.paneHandle,
	}
}

func (r storeRecords) registerSpawned(ctx context.Context, input types.SpawnRegistration, at time.Time) error {
	_, err := registration.RegisterSpawnedAgent(ctx, r.thisHost, r.db(), input, at)
	return err
}

func (r storeRecords) recordRelaunch(ctx context.Context, key string, process types.ProcessInstance, handle string, at time.Time) error {
	db := r.db()
	agent, err := processplace.PlaceHere(ctx, r.thisHost, db, key)
	if err != nil {
		return err
	}
	now := at.UnixMilli()
	if err := db.RecordProcess(ctx, agent, now, process); err != nil {
		return err
	}
	return db.SetHandle(ctx, agent, now, handle)
}

func (r storeRecords) recordedHandle(ctx context.Context, agent types.HereAgent) (orchd.Optional[string], error) {
	pane, err := r.db().PaneOf(ctx, agent)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return pane.Handle, nil
}

func (r storeRecords) paneHandle(ctx context.Context, id string, backend types.BackendId) orchd.Optional[string] {
	pane, err := processplace.HerePane(ctx, r.thisHost, r.db(), id, nil)
	if err != nil || pane == nil || !pane.Plexer.Set || pane.Plexer.Value != string(backend) {
		return orchd.Optional[string]{}
	}
	return pane.Handle
}
