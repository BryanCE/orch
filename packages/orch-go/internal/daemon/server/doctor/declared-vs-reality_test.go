package doctor

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckDeclaredVsRealityWithoutStore(t *testing.T) {
	result, err := CheckDeclaredVsReality(context.Background(), processplace.NewLiveness(testprobe.Process{}, nil), registry.NewRegistryOf(), types.OrchDir(t.TempDir()), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.ID != "declared-vs-reality" || result.Label != "Declared vs reality" || result.Status != types.CheckStatusOk || result.Detail != "no store to compare" {
		t.Fatalf("unexpected result: %#v", result)
	}
}
