package backends

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordsCapture is a backend's capture role over the agent records it was composed with.
type recordsCapture struct {
	backend string
	records types.AgentRecords
}

// CaptureThrough is a backend's capture role: an agent's captured status and result, read from the
// agent records the backend was composed with. A backend composed with none refuses.
func CaptureThrough(backend string, records types.AgentRecords) types.CaptureRole {
	return recordsCapture{backend: backend, records: records}
}

func (c recordsCapture) Read(ctx context.Context, agentID string, request types.CaptureRequest) (types.CapturedOutput, error) {
	if c.records == nil {
		return types.CapturedOutput{}, fmt.Errorf("%s capture requires an orch directory", c.backend)
	}
	return c.records.Read(ctx, agentID, request)
}
