package workerprompt

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWorkerPromptParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/worker-prompt.ts") {
		switch c.Fn {
		case "workerPlaceContext":
			var place *authority.WorkerPlace
			if len(c.Args) > 0 && string(c.Args[0]) != "null" {
				place = parity.Arg[*authority.WorkerPlace](t, c, 0)
			}
			parity.Same(t, c, WorkerPlaceContext(place))
		case "workerRules":
			parity.Same(t, c, WorkerRules(parity.Arg[types.OrchSettings](t, c, 0)))
		case "workerHeaderFor":
			distro := parity.Arg[string](t, c, 0)
			getenv := func(key string) string {
				if key == "WSL_DISTRO_NAME" {
					return distro
				}
				return ""
			}
			parity.Same(t, c, WorkerHeaderFor(getenv, parity.Arg[*types.ExtensionRole](t, c, 1), parity.Arg[types.WorkerHeaderContext](t, c, 2)))
		case "stripWorkerHeader":
			parity.Same(t, c, StripWorkerHeader(parity.Arg[string](t, c, 0)))
		case "taskWithReferences":
			parity.Same(t, c, TaskWithReferences(parity.Arg[string](t, c, 0), parity.Arg[[]types.ContextReference](t, c, 1)))
		case "prepareWorkerTask":
			parity.Same(t, c, PrepareWorkerTask(parity.Arg[string](t, c, 0)))
		case "workerPrompt":
			distro := parity.Arg[string](t, c, 0)
			getenv := func(key string) string {
				if key == "WSL_DISTRO_NAME" {
					return distro
				}
				return ""
			}
			parity.Same(t, c, WorkerPrompt(getenv, parity.Arg[string](t, c, 1), parity.Arg[bool](t, c, 2), parity.Arg[*types.ExtensionRole](t, c, 3), parity.Arg[types.WorkerHeaderContext](t, c, 4)))
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}
