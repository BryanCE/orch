package adapters

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOpencodeAdapterParity(t *testing.T) {
	adapter := &opencodeAdapter{StateFallback: true}
	for _, recorded := range parity.Calls(t, "scripts/parity/adapters/opencode.ts") {
		switch recorded.Fn {
		case "DetectState":
			got, err := adapter.DetectState(context.Background(), parity.Arg[types.StateDetectionInput](t, recorded, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, recorded, got)
		case "ExtractResult":
			got, err := adapter.ExtractResult(context.Background(), parity.Arg[types.ResultExtractionInput](t, recorded, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, recorded, got)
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
			sameArgv(t, recorded)(opencodeResume{}.Argv(parity.Arg[types.SpawnOpts](t, recorded, 0), parity.Arg[string](t, recorded, 1)))
		default:
			t.Fatalf("unknown parity function %s", recorded.Fn)
		}
	}
}

func TestOpencodeAdapterDeclaredCapabilities(t *testing.T) {
	adapter := OpencodeAdapterValue()
	if adapter.Id != orchd.Opencode || !adapter.PreferredForm.Set || adapter.PreferredForm.Value != types.FormId("server") {
		t.Fatalf("adapter identity/form: %#v", adapter)
	}
	if adapter.Server == nil {
		t.Fatal("server driver is nil")
	}
	switch harness := adapter.Harness.(type) {
	case *opencodeAdapter:
		if !harness.StateFallback {
			t.Fatal("state fallback marker is missing")
		}
	default:
		t.Fatalf("harness = %T, want the opencode adapter", adapter.Harness)
	}
}
