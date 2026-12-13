package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestGrantSentenceParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/grant-sentence.ts") {
		switch call.Fn {
		case "isGrantKind":
			parity.Same(t, call, IsGrantKind(parity.Arg[string](t, call, 0)))
		case "renderGrantRequest":
			parity.Same(t, call, RenderGrantRequest(parity.Arg[orchd.GrantRequest](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
