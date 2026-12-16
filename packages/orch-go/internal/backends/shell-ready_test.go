package backends_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type foregroundRole struct{ value types.ForegroundProcesses }

func (r foregroundRole) Read(context.Context, types.BackendHandle) (types.ForegroundProcesses, error) {
	return r.value, nil
}

type foregroundBackend struct {
	role types.ForegroundRole[types.BackendHandle]
}

func (b foregroundBackend) Foreground() types.ForegroundRole[types.BackendHandle] { return b.role }

// The recorded backend has a null foreground, or one whose read function JSON dropped;
// the script's read returns the fixed value below.
