package workerprompt_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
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

// makeDistroGetenv is the environment a worker sees, with the WSL distro it runs in.
func makeDistroGetenv(distro string) func(string) string {
	return func(key string) string {
		if key == "WSL_DISTRO_NAME" {
			return distro
		}
		return ""
	}
}

// readOptionalWorkerPlace reads the worker place the call recorded first, or nil when it was recorded as null or left out.
func readOptionalWorkerPlace(t *testing.T, c parity.Call) *placement.WorkerPlace {
	t.Helper()
	if len(c.Args) > 0 && string(c.Args[0]) != "null" {
		return parity.Arg[*placement.WorkerPlace](t, c, 0)
	}
	return nil
}

func TestWorkerPromptParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/worker-prompt.ts") {
		switch c.Fn {
		case "workerPlaceContext":
			parity.Same(t, c, workerprompt.WorkerPlaceContext(readOptionalWorkerPlace(t, c)))
		case "workerRules":
			parity.Same(t, c, workerprompt.WorkerRules(parity.Arg[types.OrchSettings](t, c, 0)))
		case "workerHeaderFor":
			getenv := makeDistroGetenv(parity.Arg[string](t, c, 0))
			extension, context := headerArgs(t, c, 1)
			parity.Same(t, c, workerprompt.WorkerHeaderFor(getenv, extension, context))
		case "stripWorkerHeader":
			parity.Same(t, c, workerprompt.StripWorkerHeader(parity.Arg[string](t, c, 0)))
		case "taskWithReferences":
			parity.Same(t, c, workerprompt.TaskWithReferences(parity.Arg[string](t, c, 0), parity.Arg[[]types.ContextReference](t, c, 1)))
		case "prepareWorkerTask":
			parity.Same(t, c, workerprompt.PrepareWorkerTask(parity.Arg[string](t, c, 0)))
		case "workerPrompt":
			getenv := makeDistroGetenv(parity.Arg[string](t, c, 0))
			extension, context := headerArgs(t, c, 3)
			parity.Same(t, c, workerprompt.WorkerPrompt(getenv, parity.Arg[string](t, c, 1), parity.Arg[bool](t, c, 2), extension, context))
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}
