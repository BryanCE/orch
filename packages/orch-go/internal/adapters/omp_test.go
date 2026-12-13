package adapters

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type ompCatalogue struct{ output string }

func (c ompCatalogue) Read(bin string, argv []string, _ *string) string    { return c.output }
func (ompCatalogue) Warm(context.Context, string, []string, *string) error { return nil }
func (ompCatalogue) Forget()                                               {}

func TestOmpParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/adapters/omp.ts") {
		switch recorded.Fn {
		case "parseOmpModelsOutput":
			parity.Same(t, recorded, parseOmpModelsOutput(parity.Arg[string](t, recorded, 0)))
		case "restrictedInteractiveArgv":
			parity.Same(t, recorded, NewOmpAdapter("", nil).RestrictedInteractiveArgv(parity.Arg[types.SpawnOpts](t, recorded, 0)))
		case "interactiveArgv":
			parity.Same(t, recorded, NewOmpAdapter("", nil).InteractiveArgv(parity.Arg[types.SpawnOpts](t, recorded, 0)))
		case "restrictedHeadlessCmd":
			parity.Same(t, recorded, NewOmpAdapter("", nil).RestrictedHeadlessCmd(parity.Arg[string](t, recorded, 0), parity.Arg[types.SpawnOpts](t, recorded, 1)))
		case "settingsDefaultModel":
			parity.Same(t, recorded, ompSettingsModelInHome(t, parity.Arg[*string](t, recorded, 0)))
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

func ompSettingsModelInHome(t *testing.T, content *string) *string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	agentDir := filepath.Join(home, ".omp", "agent")
	if err := os.MkdirAll(agentDir, 0o777); err != nil {
		t.Fatal(err)
	}
	if content != nil {
		if err := os.WriteFile(filepath.Join(agentDir, "settings.json"), []byte(*content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	return NewOmpAdapter("", nil).DefaultModelString()
}

func TestOmpAdapterArgvAndRoles(t *testing.T) {
	adapter := NewOmpAdapter(t.TempDir(), nil)
	if got := adapter.InteractiveArgv(types.SpawnOpts{}); !reflect.DeepEqual(got, []string{"omp"}) {
		t.Fatalf("interactive argv = %q", got)
	}
	worker := types.SpawnOpts{Workers: &types.WorkerPolicy{BuiltinTools: false, AllowTools: []string{"read"}, InheritSkills: false}}
	want := []string{"omp", "--no-tools", "--tools", "read", "--no-skills"}
	if got := adapter.RestrictedInteractiveArgv(worker); !reflect.DeepEqual(got, want) {
		t.Fatalf("restricted argv = %q, want %q", got, want)
	}
	if got := adapter.RestrictedHeadlessCmd("prompt", worker); got[len(got)-1] != "prompt" {
		t.Fatalf("headless argv does not end with the prompt: %q", got)
	}
	declared := adapter.Declared()
	if declared.Id != orchd.Omp || declared.WorkerLaunch == nil || declared.SessionEnvMarker == nil || *declared.SessionEnvMarker != "OMP_SESSION_ID" {
		t.Fatalf("declared adapter lost a role: %+v", declared)
	}
}

func TestOmpListModelsUsesHarnessCommand(t *testing.T) {
	adapter := NewOmpAdapter("", nil)
	catalogue := ompCatalogue{output: `{"models":[{"provider":"openai","id":"gpt-5"}]}`}
	got := adapter.ListModels(catalogue)
	if len(got) != 1 || got[0].Spec != "openai/gpt-5" {
		t.Fatalf("models = %+v", got)
	}
}
