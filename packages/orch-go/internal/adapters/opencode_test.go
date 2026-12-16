package adapters_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOpencodeAdapterParity(t *testing.T) {
	adapter := &adapters.XopencodeAdapter{StateFallback: true}
	for _, recorded := range parity.Calls(t, "scripts/parity/adapters/opencode.ts") {
		switch recorded.Fn {
		case "DetectState":
			sameOrFatal[orchd.AgentState](t, recorded)(adapter.DetectState(context.Background(), parity.Arg[types.StateDetectionInput](t, recorded, 0)))
		case "ExtractResult":
			sameOrFatal[orchd.Optional[string]](t, recorded)(adapter.ExtractResult(context.Background(), parity.Arg[types.ResultExtractionInput](t, recorded, 0)))
		case "InteractiveArgv":
			sameArgv(t, recorded)(adapter.InteractiveArgv(parity.Arg[types.SpawnOpts](t, recorded, 0)))
		case "HeadlessCmd":
			sameArgv(t, recorded)(adapter.HeadlessCmd(parity.Arg[string](t, recorded, 0), parity.Arg[types.SpawnOpts](t, recorded, 1)))
		case "Message":
			parity.Same(t, recorded, adapter.Message(parity.Arg[types.MessageRequest](t, recorded, 0)))
		case "ListModels":
			parity.Same(t, recorded, adapter.ListModels(fakeCatalogue{output: "provider/model\ninvalid\nother/model-2\n"}))
		case "LifecycleCmd":
			parity.Same(t, recorded, adapter.LifecycleCmd(parity.Arg[types.LifecycleVerb](t, recorded, 0)))
		case "ResumeArgv":
			sameArgv(t, recorded)(adapters.XopencodeResume{}.Argv(parity.Arg[types.SpawnOpts](t, recorded, 0), parity.Arg[types.SessionId](t, recorded, 1)))
		default:
			t.Fatalf("unknown parity function %s", recorded.Fn)
		}
	}
}

// sameOrFatal checks a value against the recorded result, and fails the test at once on an error.
func sameOrFatal[T any](t *testing.T, recorded parity.Call) func(T, error) {
	return func(got T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, recorded, got)
	}
}

func TestOpencodeAdapterDeclaredCapabilities(t *testing.T) {
	adapter := adapters.OpencodeAdapterValue()
	if adapter.Id != orchd.Opencode || !adapter.PreferredForm.Set || adapter.PreferredForm.Value != types.FormId("server") {
		t.Fatalf("adapter identity/form: %#v", adapter)
	}
	if adapter.Server == nil {
		t.Fatal("server driver is nil")
	}
	switch harness := adapter.Harness.(type) {
	case *adapters.XopencodeAdapter:
		if !harness.StateFallback {
			t.Fatal("state fallback marker is missing")
		}
	default:
		t.Fatalf("harness = %T, want the opencode adapter", adapter.Harness)
	}
}
