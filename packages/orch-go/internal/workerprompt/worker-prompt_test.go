package workerprompt

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// headerArgs reads the extension and the header context that start at index first. The recorder
// leaves an undefined argument out of the list, so an absent extension leaves the context there.
func headerArgs(t *testing.T, c parity.Call, first int) (*types.ExtensionRole, types.WorkerHeaderContext) {
	t.Helper()
	if len(c.Args) == first+1 {
		return nil, parity.Arg[types.WorkerHeaderContext](t, c, first)
	}
	return parity.Arg[*types.ExtensionRole](t, c, first), parity.Arg[types.WorkerHeaderContext](t, c, first+1)
}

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
			extension, context := headerArgs(t, c, 1)
			parity.Same(t, c, WorkerHeaderFor(getenv, extension, context))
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
			extension, context := headerArgs(t, c, 3)
			parity.Same(t, c, WorkerPrompt(getenv, parity.Arg[string](t, c, 1), parity.Arg[bool](t, c, 2), extension, context))
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}
