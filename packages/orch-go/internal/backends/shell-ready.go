// Package backends ports backend helper functions.
package backends

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ForegroundOf returns what runs in a place now, or nothing when its environment cannot say.
func ForegroundOf(ctx context.Context, backend interface {
	Foreground() types.ForegroundRole[types.BackendHandle]
}, handle types.BackendHandle) (types.ForegroundProcesses, error) {
	if role := backend.Foreground(); role != nil {
		return role.Read(ctx, handle)
	}
	return types.ForegroundProcesses{Processes: []string{}}, nil
}
