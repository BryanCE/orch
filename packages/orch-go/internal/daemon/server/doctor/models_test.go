package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type doctorModelCatalogue struct{ output string }

func (c doctorModelCatalogue) Read(string, []string, orchd.Optional[string]) string { return c.output }
func (doctorModelCatalogue) Warm(context.Context, string, []string, orchd.Optional[string]) error {
	return nil
}
func (doctorModelCatalogue) Forget() error { return nil }

func TestCheckHarnessModelsParity(t *testing.T) {
	const output = "provider model context maxTokens input cost\nopenai gpt-4 1 2 3 4"
	for index, recorded := range parity.Calls(t, "scripts/parity/daemon/server/doctor/models.ts") {
		var catalogue doctorModelCatalogue
		if index != 0 {
			catalogue.output = output
		}
		settings := parity.Arg[*types.OrchSettings](t, recorded, 0)
		harness := parity.Arg[types.AdapterId](t, recorded, 1)
		got, err := doctor.ExportCheckModelsOfHarness(settings, harness, catalogue, "", nil)
		if err != nil {
			t.Fatalf("checkModelsOfHarness() error: %v", err)
		}
		parity.Same(t, recorded, got)
	}
}

func TestCheckHarnessModelsWithoutCatalogueRole(t *testing.T) {
	got := doctor.ExportCheckHarnessModels(nil, types.AdapterId("pi"), doctorModelCatalogue{}, types.AgentAdapter{})
	if got.Status != types.CheckStatusSkip || got.Detail != "pi enumerates no catalogue of its own" {
		t.Fatalf("checkHarnessModels() = %#v, want skip for missing model role", got)
	}
}

func TestCheckHarnessModelsUnknownAdapter(t *testing.T) {
	_, err := doctor.ExportCheckModelsOfHarness(nil, types.AdapterId("unknown"), doctorModelCatalogue{}, "", nil)
	if err == nil {
		t.Fatal("checkModelsOfHarness() accepted an unknown adapter")
	}
}

var _ types.ModelCatalogue = doctorModelCatalogue{}
