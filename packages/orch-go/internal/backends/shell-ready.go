// Package backends ports backend helper functions.
package backends

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// ForegroundOf returns what runs in a place now, or nothing when its environment cannot say.
func ForegroundOf(backend interface {
	Foreground() types.ForegroundRole[types.BackendHandle]
}, handle types.BackendHandle) types.ForegroundProcesses {
	if role := backend.Foreground(); role != nil {
		return role.Read(handle)
	}
	return types.ForegroundProcesses{Processes: []string{}}
}
