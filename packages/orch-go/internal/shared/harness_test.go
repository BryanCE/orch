package shared

import (
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHarnessParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/harness.ts") {
		switch call.Fn {
		case "noCompaction":
			parity.Same(t, call, types.CompactionLaunch{Env: map[string]string{}, Args: []string{}})
		case "noExtension":
			parity.Same(t, call, types.ExtensionRole{Id: "none"})
		case "launchCompaction":
			role := LaunchCompaction(func(tokens float64) types.CompactionLaunch {
				return types.CompactionLaunch{Env: map[string]string{"LIMIT": fmt.Sprint(tokens)}, Args: []string{}}
			}, []string{"LIMIT"})
			model := "model"
			parity.Same(t, call, role.Launch(map[string]float64{"model": 123}, &model))
		case "buildInteractiveArgv":
			parity.Same(t, call, BuildInteractiveArgv(parity.Arg[string](t, call, 0), parity.Arg[types.SpawnOpts](t, call, 1)))
		case "buildHeadlessArgv":
			parity.Same(t, call, BuildHeadlessArgv(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[types.SpawnOpts](t, call, 2), parity.Arg[string](t, call, 3)))
		case "isAdapterId":
			parity.Same(t, call, IsAdapterId(parity.Arg[string](t, call, 0)))
		case "isLifecycleVerb":
			parity.Same(t, call, IsLifecycleVerb(parity.Arg[string](t, call, 0)))
		case "echoesPrompts":
			parity.Same(t, call, EchoesPrompts(parity.Arg[types.ExtensionRole](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
