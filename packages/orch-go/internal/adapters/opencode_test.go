package adapters_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// sameOrFatal checks a value against the recorded result, and fails the test at once on an error.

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
