package types

import "context"

// AgentRecords is what a backend reads and records about the agents it runs. orchd supplies it: a
// backend never knows what holds the records.
type AgentRecords interface {
	// CaptureRole reads an agent's captured status and result.
	CaptureRole
	// RegisterSpawned records a new agent a backend started.
	RegisterSpawned(ctx context.Context, input SpawnRegistration) error
	// RecordRelaunch records a new process and handle for an agent the records already hold.
	RecordRelaunch(ctx context.Context, key string, process ProcessInstance, handle string) error
	// RecordedHandle is the handle recorded for an agent that runs here, or nil when it has none.
	RecordedHandle(ctx context.Context, agent HereAgent) (*string, error)
	// PaneHandle is the handle of the pane an agent sits in on this machine under backend, or nil
	// when it has none there.
	PaneHandle(ctx context.Context, id string, backend BackendId) *string
	// StatusState is the state of an agent's latest status, or nil when it has none.
	StatusState(ctx context.Context, key string) (*string, error)
}
