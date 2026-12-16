package backends_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// An undefined requested label is left out of the recorded arguments.

// launchArgs is the adapter the parity script records for launchProgram: the argv each launch
// method returns.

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
