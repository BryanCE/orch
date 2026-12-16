package backends_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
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

func TestForegroundOfParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/shell-ready.ts") {
		var backend foregroundBackend
		// The recorded backend has a null foreground, or one whose read function JSON dropped;
		// the script's read returns the fixed value below.
		var recorded struct {
			Foreground json.RawMessage `json:"foreground"`
		}
		if err := json.Unmarshal(call.Args[0], &recorded); err != nil {
			t.Fatal(err)
		}
		if string(recorded.Foreground) != "null" {
			shellPid, foregroundPid := int64(12), int64(34)
			value := types.ForegroundProcesses{ShellPID: orchd.Some(shellPid), ForegroundPID: orchd.Some(foregroundPid), Processes: []string{"sh", "π"}}
			var role types.ForegroundRole[types.BackendHandle] = foregroundRole{value: value}
			backend.role = role
		}
		got, err := backends.ForegroundOf(context.Background(), backend, types.PlacedHandle("h"))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	}
}
