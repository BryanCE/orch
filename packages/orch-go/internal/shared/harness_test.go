package shared_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type installedVersionRoleFake struct {
	calls   int
	timeout int64
	version orchd.Optional[string]
}

func (f *installedVersionRoleFake) Installed(timeout int64) orchd.Optional[string] {
	f.calls++
	f.timeout = timeout
	return f.version
}

func TestSpawnExtensionUsesVersionRole(t *testing.T) {
	required := ">=1.0.0"
	installed := "1.2.3"
	fake := &installedVersionRoleFake{version: orchd.Some(installed)}
	adapter := types.AgentAdapter{
		Id:         "fake",
		Version:    fake,
		Extensions: []types.ExtensionRole{{Id: "plugin", Supported: orchd.Some(required)}},
	}
	chosen := "plugin"
	got, err := shared.SpawnExtension(adapter, orchd.Some(chosen), 321, func(reason string) error { return fmt.Errorf("%s", reason) })
	if err != nil || string(got.Id) != chosen {
		t.Fatalf("SpawnExtension = %+v, %v", got, err)
	}
	if fake.calls != 1 || fake.timeout != 321 {
		t.Fatalf("version calls = %d at %dms, want one at 321ms", fake.calls, fake.timeout)
	}
}

func TestSpawnExtensionWithoutVersionRole(t *testing.T) {
	required := "<1.0.0"
	adapter := types.AgentAdapter{
		Id:         "fake",
		Extensions: []types.ExtensionRole{{Id: "plugin", Supported: orchd.Some(required)}},
	}
	chosen := "plugin"
	got, err := shared.SpawnExtension(adapter, orchd.Some(chosen), 321, func(reason string) error { return fmt.Errorf("%s", reason) })
	if err != nil || string(got.Id) != chosen {
		t.Fatalf("SpawnExtension without version role = %+v, %v", got, err)
	}
}

func TestHarnessParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/harness.ts") {
		switch call.Fn {
		case "noCompaction":
			parity.Same(t, call, types.CompactionLaunch{Env: map[string]string{}, Args: []string{}})
		case "noExtension":
			parity.Same(t, call, types.ExtensionRole{Id: "none"})
		case "launchCompaction":
			role := shared.LaunchCompaction(func(tokens float64) types.CompactionLaunch {
				return types.CompactionLaunch{Env: map[string]string{"LIMIT": fmt.Sprint(tokens)}, Args: []string{}}
			}, []string{"LIMIT"})
			parity.Same(t, call, role.Launch(map[string]float64{"model": 123}, orchd.Some("model")))
		case "buildInteractiveArgv":
			parity.Same(t, call, shared.BuildInteractiveArgv(parity.Arg[string](t, call, 0), parity.Arg[types.SpawnOpts](t, call, 1)))
		case "buildHeadlessArgv":
			parity.Same(t, call, shared.BuildHeadlessArgv(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[types.SpawnOpts](t, call, 2), parity.Arg[string](t, call, 3)))
		case "isAdapterId":
			parity.Same(t, call, shared.IsAdapterId(parity.Arg[string](t, call, 0)))
		case "isLifecycleVerb":
			parity.Same(t, call, shared.IsLifecycleVerb(parity.Arg[string](t, call, 0)))
		case "echoesPrompts":
			parity.Same(t, call, shared.EchoesPrompts(parity.Arg[types.ExtensionRole](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
