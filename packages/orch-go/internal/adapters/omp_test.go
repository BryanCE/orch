package adapters_test

import (
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOmpAdapterArgvAndRoles(t *testing.T) {
	adapter := adapters.NewOmpAdapter(t.TempDir(), nil)
	if got := mustArgv(t)(adapter.InteractiveArgv(types.SpawnOpts{})); !reflect.DeepEqual(got, []string{"omp"}) {
		t.Fatalf("interactive argv = %q", got)
	}
	worker := types.SpawnOpts{Workers: &types.WorkerPolicy{BuiltinTools: false, AllowTools: []string{"read"}, InheritSkills: false}}
	want := []string{"omp", "--no-tools", "--tools", "read", "--no-skills"}
	if got := mustArgv(t)(adapter.RestrictedInteractiveArgv(worker)); !reflect.DeepEqual(got, want) {
		t.Fatalf("restricted argv = %q, want %q", got, want)
	}
	if got := mustArgv(t)(adapter.RestrictedHeadlessCmd("prompt", worker)); got[len(got)-1] != "prompt" {
		t.Fatalf("headless argv does not end with the prompt: %q", got)
	}
	declared := adapter.Declared()
	if declared.Id != orchd.Omp || declared.WorkerLaunch == nil || !declared.SessionEnvMarker.Set || declared.SessionEnvMarker.Value != "OMP_SESSION_ID" {
		t.Fatalf("declared adapter lost a role: %+v", declared)
	}
}

func TestOmpListModelsUsesHarnessCommand(t *testing.T) {
	adapter := adapters.NewOmpAdapter("", nil)
	catalogue := fakeCatalogue{output: `{"models":[{"provider":"openai","id":"gpt-5"}]}`}
	got := adapter.ListModels(catalogue)
	if len(got) != 1 || got[0].Spec != "openai/gpt-5" {
		t.Fatalf("models = %+v", got)
	}
}
