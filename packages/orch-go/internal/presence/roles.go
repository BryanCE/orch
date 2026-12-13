package presence

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type captureRole struct {
	db *store.Store
}

// CreateCaptureRole reads only orch-owned captured status/result files; no plexer screen is consulted.
func CreateCaptureRole(db *store.Store) types.CaptureRole {
	return captureRole{db: db}
}

// CreateBackendCaptureRole creates a backend capture role bound to the store the backend learns after construction.
func CreateBackendCaptureRole(backend string, db func() *store.Store) types.CaptureRole {
	return backendCaptureRole{backend: backend, db: db}
}

type backendCaptureRole struct {
	backend string
	db      func() *store.Store
}

func (r backendCaptureRole) Read(ctx context.Context, agentID string, request types.CaptureRequest) (types.CapturedOutput, error) {
	db := r.db()
	if db == nil {
		return types.CapturedOutput{}, fmt.Errorf("%s capture requires an orch directory", r.backend)
	}
	return captureRole{db: db}.Read(ctx, agentID, request)
}

func (r captureRole) Read(ctx context.Context, agentID string, request types.CaptureRequest) (types.CapturedOutput, error) {
	entry, err := PresenceEntry(ctx, r.db, agentID)
	if err != nil {
		return types.CapturedOutput{}, err
	}
	if entry == nil {
		return types.CapturedOutput{}, fmt.Errorf("cannot capture %s: no presence record", agentID)
	}
	var status json.RawMessage
	var result json.RawMessage
	if request.Source == nil || *request.Source != types.CaptureSourceResult {
		status, err = json.Marshal(entry.Status)
		if err != nil {
			return types.CapturedOutput{}, err
		}
	}
	if request.Source == nil || *request.Source != types.CaptureSourceStatus {
		result, err = json.Marshal(entry.Result)
		if err != nil {
			return types.CapturedOutput{}, err
		}
	}
	return types.CapturedOutput{Status: status, Result: result}, nil
}
