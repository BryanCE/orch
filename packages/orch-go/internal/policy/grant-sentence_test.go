package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"
)

func TestGrantSentenceParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/grant-sentence.ts") {
		switch call.Fn {
		case "isGrantKind":
			parity.Same(t, call, policy.IsGrantKind(parity.Arg[string](t, call, 0)))
		case "renderGrantRequest":
			parity.Same(t, call, policy.RenderGrantRequest(parity.Arg[orchd.GrantRequest](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
