package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAdapterConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/adapter.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "ADAPTER_IDS":
				parity.Same(t, call, orchd.AdapterIdValues)
			case "LIFECYCLE_VERBS":
				parity.Same(t, call, []types.LifecycleVerb{types.LifecycleVerbReset, types.LifecycleVerbReload, types.LifecycleVerbRestart})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
