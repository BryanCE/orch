package backends_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestBackendParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/backend.ts") {
		switch call.Fn {
		case "homeLabel":
			// An undefined requested label is left out of the recorded arguments.
			var requested orchd.Optional[string]
			if len(call.Args) > 1 {
				requested = parity.Arg[orchd.Optional[string]](t, call, 1)
			}
			parity.Same(t, call, backends.HomeLabel(parity.Arg[backends.HomeSubject](t, call, 0), requested))
		case "launchProgram":
			launch := parity.Arg[launchArgs](t, call, 0)
			adapter := types.AgentAdapter{Id: types.AdapterId(launch.ID), Harness: launchHarness{argv: launch.LaunchArgv}}
			if launch.WorkerLaunch != nil {
				adapter.WorkerLaunch = launchWorker{argv: launch.WorkerLaunch.RestrictedArgv}
			}
			got, err := backends.LaunchProgram(adapter, parity.Arg[types.BackendSpawnOpts](t, call, 1))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

// launchArgs is the adapter the parity script records for launchProgram: the argv each launch
// method returns.
type launchArgs struct {
	ID           string `json:"id"`
	WorkerLaunch *struct {
		RestrictedArgv []string `json:"restrictedArgvData"`
	} `json:"workerLaunch"`
	LaunchArgv []string `json:"launchArgv"`
}

type launchHarness struct {
	types.HarnessRole
	argv []string
}

func (h launchHarness) InteractiveArgv(types.SpawnOpts) ([]string, error) { return h.argv, nil }

type launchWorker struct {
	types.WorkerLaunchRole
	argv []string
}

func (w launchWorker) RestrictedInteractiveArgv(types.SpawnOpts) ([]string, error) {
	return w.argv, nil
}
