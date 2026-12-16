package admission_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestModelOn(t *testing.T) {
	if got := admission.ModelOn(types.AdapterId("claude"), "claude/opus"); got != "opus" {
		t.Fatalf("modelOn prefixed = %q", got)
	}
	if got := admission.ModelOn(types.AdapterId("claude"), "opus"); got != "opus" {
		t.Fatalf("modelOn bare = %q", got)
	}
}

func TestResolveAdapterOrDieRefusesUnknown(t *testing.T) {
	_, err := admission.ResolveAdapterOrDie("no-such-harness", t.TempDir(), nil)
	if err == nil {
		t.Fatal("want a refusal")
	}
	var refused refusal.SpawnRefusalError
	if !errors.As(err, &refused) {
		t.Fatalf("want a SpawnRefusalError, got %T", err)
	}
}

func TestResolveAdapterOrDieKnown(t *testing.T) {
	adapter, err := admission.ResolveAdapterOrDie(string(orchd.AdapterIdValues[0]), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(adapter.Id) != string(orchd.AdapterIdValues[0]) {
		t.Fatalf("adapter id = %q", adapter.Id)
	}
}

func TestLaunchArgvFallsBackToInteractive(t *testing.T) {
	adapter, err := admission.ResolveAdapterOrDie(string(orchd.AdapterIdValues[0]), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	adapter.WorkerLaunch = nil
	if argv, err := admission.LaunchArgv(adapter, types.LaunchPolicy{}, admission.LaunchTuning{}, types.OrchDir(t.TempDir())); err != nil || len(argv) == 0 {
		t.Fatal("want an interactive argv")
	}
}

// emptyCatalogue answers every model listing with no output, as a catalogue does before any harness
// has been queried.
type emptyCatalogue struct{}

func (emptyCatalogue) Read(string, []string, orchd.Optional[string]) string {
	return ""
}

func (emptyCatalogue) Warm(context.Context, string, []string, orchd.Optional[string]) error {
	return nil
}

func (emptyCatalogue) Forget() error { return nil }

func TestOfferedModelsCoversEveryHarness(t *testing.T) {
	offered, err := admission.OfferedModels(emptyCatalogue{}, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, harness := range orchd.AdapterIdValues {
		if _, ok := offered[string(harness)]; !ok {
			t.Fatalf("no entry for %s", harness)
		}
	}
}
