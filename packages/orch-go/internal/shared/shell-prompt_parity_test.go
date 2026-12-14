package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestShellPromptParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/shell-prompt.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "atShellPrompt":
				foreground := parity.Arg[ForegroundProcesses](t, call, 0)
				parity.Same(t, call, AtShellPrompt(foreground))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
