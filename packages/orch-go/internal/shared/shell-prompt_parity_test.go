package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestShellPromptParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/shell-prompt.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "atShellPrompt":
				foreground := parity.Arg[shared.ForegroundProcesses](t, call, 0)
				parity.Same(t, call, shared.AtShellPrompt(foreground))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
