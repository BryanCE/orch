package types

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// AgentRecords is what a backend reads and records about the agents it runs. orchd supplies it: a
// backend never knows what holds the records.
type AgentRecords struct {
	// RegisterSpawned records a new agent a backend started, stamped at.
	RegisterSpawned func(ctx context.Context, input SpawnRegistration, at time.Time) error
	// RecordRelaunch records a new process and handle for an agent the records already hold.
	RecordRelaunch func(ctx context.Context, key string, process ProcessInstance, handle string, at time.Time) error
	// RecordedHandle is the handle recorded for an agent that runs here, or absent when it has none.
	RecordedHandle func(ctx context.Context, agent HereAgent) (orchd.Optional[string], error)
	// PaneHandle is the handle of the pane an agent sits in on this machine under backend, or nil
	// when it has none there.
	PaneHandle func(ctx context.Context, id string, backend BackendId) orchd.Optional[string]
}
