package placement

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSpawnerParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/policy/spawner.ts") {
		switch testCall.Fn {
		case "ORCH_ENV_VARS":
			parity.Same(t, testCall, []string{orchd.LaunchEnv, "ORCH_ENVIRONMENT", "ORCH_DIR", "ORCH_PROJECT", "ORCH_SPACE", "ORCH_HARNESS"})
		case "maySpawnBelow":
			self := parity.Arg[orchd.SelfResult](t, testCall, 0)
			parity.Same(t, testCall, MaySpawnBelow(self.Depth, parity.Arg[int64](t, testCall, 1)))
		case "workerHeaderContextOf":
			self := parity.Arg[orchd.SelfResult](t, testCall, 0)
			settings := parity.Arg[types.OrchSettings](t, testCall, 1)
			place := optionalArg[*WorkerPlace](t, testCall, 2)
			parity.Same(t, testCall, WorkerHeaderContextOf(self, settings, place))
		case "agentLaunchEnv":
			parity.Same(t, testCall, AgentLaunchEnv(parity.Arg[types.BackendSpawnOpts](t, testCall, 0), parity.Arg[map[string]*string](t, testCall, 1)))
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
