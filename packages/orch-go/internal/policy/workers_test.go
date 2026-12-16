package policy

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWorkersParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/policy/workers.ts") {
		switch testCall.Fn {
		case "WORKER_ENV":
			parity.Same(t, testCall, WorkerEnv)
		case "ORCH_TOOLS":
			parity.Same(t, testCall, OrchTools)
		case "isWorkerLaunch":
			parity.Same(t, testCall, IsWorkerLaunch(parity.Arg[map[string]string](t, testCall, 0)))
		case "roleEnv":
			parity.Same(t, testCall, RoleEnv(parity.Arg[bool](t, testCall, 0)))
		case "policyTools":
			parity.Same(t, testCall, PolicyTools(parity.Arg[workerPolicy](t, testCall, 0)))
		case "workerPolicyFrom":
			parity.Same(t, testCall, WorkerPolicyFrom(parity.Arg[types.OrchSettings](t, testCall, 0)))
		case "readOnlyPolicy":
			parity.Same(t, testCall, ReadOnlyPolicy(parity.Arg[types.OrchSettings](t, testCall, 0), parity.Arg[ReadOnly](t, testCall, 1), parity.Arg[types.ToolVocabulary](t, testCall, 2)))
		case "contextArgv":
			parity.Same(t, testCall, ContextArgv(parity.Arg[types.ContextSwitches](t, testCall, 0), parity.Arg[types.SpawnOpts](t, testCall, 1)))
		case "policyEnv":
			// The recorder leaves the undefined model out of the list, so the policy is argument 1 when
			// the call passed one, and the call has no second argument when it passed none.
			var policy *workerPolicy
			if len(testCall.Args) > 1 {
				policy = parity.Arg[*workerPolicy](t, testCall, 1)
			}
			parity.Same(t, testCall, PolicyEnv(parity.Arg[types.AgentAdapter](t, testCall, 0), orchd.Optional[string]{}, policy))
		case "policyEnvNames":
			parity.Same(t, testCall, PolicyEnvNames(parity.Arg[types.AgentAdapter](t, testCall, 0)))
		case "compactionArgs":
			parity.Same(t, testCall, CompactionArgs(parity.Arg[types.AgentAdapter](t, testCall, 0), parity.Arg[types.SpawnOpts](t, testCall, 1)))
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
