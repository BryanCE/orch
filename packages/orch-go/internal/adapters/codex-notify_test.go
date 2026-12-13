package adapters

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCodexNotifyParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/adapters/codex-notify.ts") {
		switch recorded.Fn {
		case "codexNotifyShimPath":
			parity.Same(t, recorded, CodexNotifyShimPath(parity.Arg[string](t, recorded, 0)))
		case "codexNotifyArgv":
			parity.Same(t, recorded, CodexNotifyArgv(func(string) string { return "" }, parity.Arg[string](t, recorded, 0), parity.Arg[runtime.OrchRuntime](t, recorded, 1), parity.Arg[types.ShimScope](t, recorded, 2)))
		case "editCodexNotifyConfig":
			parity.Same(t, recorded, EditCodexNotifyConfig(parity.Arg[string](t, recorded, 0), parity.Arg[[]string](t, recorded, 1)))
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}
