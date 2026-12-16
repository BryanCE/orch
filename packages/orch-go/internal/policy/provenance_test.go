package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestProvenanceParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/provenance.ts") {
		lookup := parity.Arg[map[string]policy.ProvenanceNode](t, call, 0)
		id := parity.Arg[string](t, call, 1)
		switch call.Fn {
		case "ancestorsOf":
			parity.Same(t, call, policy.AncestorsOf(lookup, id))
		case "depthOf":
			parity.Same(t, call, policy.DepthOf(lookup, id))
		case "isDescendantOf":
			parity.Same(t, call, policy.IsDescendantOf(lookup, id, types.AgentId(parity.Arg[string](t, call, 2))))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
