package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWorkersParity(t *testing.T) {
	answers := workersAnswers()
	for _, testCall := range parity.Calls(t, "scripts/parity/policy/workers.ts") {
		answer, known := answers[testCall.Fn]
		if !known {
			t.Fatalf("unknown function %q", testCall.Fn)
		}
		parity.Same(t, testCall, answer(t, testCall))
	}
}

// workersAnswers maps each TypeScript function the parity script calls to the Go answer for one call.
func workersAnswers() map[string]func(*testing.T, parity.Call) any {
	return map[string]func(*testing.T, parity.Call) any{
		"WORKER_ENV": func(t *testing.T, testCall parity.Call) any { return policy.WorkerEnv },
		"ORCH_TOOLS": func(t *testing.T, testCall parity.Call) any { return policy.OrchTools },
		"isWorkerLaunch": func(t *testing.T, testCall parity.Call) any {
			return policy.IsWorkerLaunch(parity.Arg[map[string]string](t, testCall, 0))
		},
		"roleEnv": func(t *testing.T, testCall parity.Call) any { return policy.RoleEnv(parity.Arg[bool](t, testCall, 0)) },
		"policyTools": func(t *testing.T, testCall parity.Call) any {
			return policy.PolicyTools(parity.Arg[policy.WorkerPolicy](t, testCall, 0))
		},
		"workerPolicyFrom": func(t *testing.T, testCall parity.Call) any {
			return policy.WorkerPolicyFrom(parity.Arg[types.OrchSettings](t, testCall, 0))
		},
		"readOnlyPolicy": func(t *testing.T, testCall parity.Call) any {
			return policy.ReadOnlyPolicy(parity.Arg[types.OrchSettings](t, testCall, 0), parity.Arg[policy.ReadOnly](t, testCall, 1), parity.Arg[types.ToolVocabulary](t, testCall, 2))
		},
		"contextArgv": func(t *testing.T, testCall parity.Call) any {
			return policy.ContextArgv(parity.Arg[types.ContextSwitches](t, testCall, 0), parity.Arg[types.SpawnOpts](t, testCall, 1))
		},
		"policyEnvNames": func(t *testing.T, testCall parity.Call) any {
			return policy.PolicyEnvNames(parity.Arg[types.AgentAdapter](t, testCall, 0))
		},
		"compactionArgs": func(t *testing.T, testCall parity.Call) any {
			return policy.CompactionArgs(parity.Arg[types.AgentAdapter](t, testCall, 0), parity.Arg[types.SpawnOpts](t, testCall, 1))
		},
		"policyEnv": policyEnvAnswer,
	}
}

// policyEnvAnswer is PolicyEnv's answer. The recorder leaves the undefined model out of the list, so
// the policy is argument 1 when the call passed one, and the call has no second argument when it
// passed none.
func policyEnvAnswer(t *testing.T, testCall parity.Call) any {
	var workers *policy.WorkerPolicy
	if len(testCall.Args) > 1 {
		workers = parity.Arg[*policy.WorkerPolicy](t, testCall, 1)
	}
	return policy.PolicyEnv(parity.Arg[types.AgentAdapter](t, testCall, 0), orchd.Optional[string]{}, workers)
}
