package doctor_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type doctorModelCatalogue struct{ output string }

func (c doctorModelCatalogue) Read(string, []string, orchd.Optional[string]) string { return c.output }
func (doctorModelCatalogue) Warm(context.Context, string, []string, orchd.Optional[string]) error {
	return nil
}
func (doctorModelCatalogue) Forget() error { return nil }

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
