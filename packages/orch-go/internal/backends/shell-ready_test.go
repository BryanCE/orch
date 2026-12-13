package backends

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type testHandle string

func (testHandle) Kind() types.BackendHandleKind { return "placed" }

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
		if string(call.Args[0]) != "null" {
			var value types.ForegroundProcesses
			if err := json.Unmarshal(call.Args[0], &value); err != nil {
				t.Fatal(err)
			}
			var role types.ForegroundRole[types.BackendHandle] = foregroundRole{value: value}
			backend.role = role
		}
		got, err := ForegroundOf(context.Background(), backend, testHandle("h"))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	}
}
