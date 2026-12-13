package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

type provenanceCase struct {
	Lookup     map[string]ProvenanceNode `json:"lookup"`
	ID         string                    `json:"id"`
	AncestorID string                    `json:"ancestorId"`
}

func TestProvenanceParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/provenance.ts") {
		lookup := parity.Arg[map[string]ProvenanceNode](t, call, 0)
		id := parity.Arg[string](t, call, 1)
		switch call.Fn {
		case "ancestorsOf":
			parity.Same(t, call, AncestorsOf(lookup, id))
		case "depthOf":
			parity.Same(t, call, DepthOf(lookup, id))
		case "isDescendantOf":
			parity.Same(t, call, IsDescendantOf(lookup, id, parity.Arg[string](t, call, 2)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
