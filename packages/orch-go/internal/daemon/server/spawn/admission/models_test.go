package admission

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestModelOn(t *testing.T) {
	if got := modelOn(types.AdapterId("claude"), "claude/opus"); got != "opus" {
		t.Fatalf("modelOn prefixed = %q", got)
	}
	if got := modelOn(types.AdapterId("claude"), "opus"); got != "opus" {
		t.Fatalf("modelOn bare = %q", got)
	}
}

func TestResolveAdapterOrDieRefusesUnknown(t *testing.T) {
	_, err := ResolveAdapterOrDie("no-such-harness", t.TempDir(), nil)
	if err == nil {
		t.Fatal("want a refusal")
	}
	if _, ok := err.(refusal.SpawnRefusalError); !ok {
		t.Fatalf("want a SpawnRefusalError, got %T", err)
	}
}

func TestResolveAdapterOrDieKnown(t *testing.T) {
	adapter, err := ResolveAdapterOrDie(string(types.ADAPTER_IDS[0]), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(adapter.Id) != string(types.ADAPTER_IDS[0]) {
		t.Fatalf("adapter id = %q", adapter.Id)
	}
}

func TestLaunchArgvFallsBackToInteractive(t *testing.T) {
	adapter, err := ResolveAdapterOrDie(string(types.ADAPTER_IDS[0]), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	adapter.WorkerLaunch = nil
	if argv := LaunchArgv(adapter, types.LaunchPolicy{}, LaunchTuning{}, types.OrchDir(t.TempDir())); len(argv) == 0 {
		t.Fatal("want an interactive argv")
	}
}

func TestOfferedModelsCoversEveryHarness(t *testing.T) {
	offered, err := OfferedModels(nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, harness := range types.ADAPTER_IDS {
		if _, ok := offered[string(harness)]; !ok {
			t.Fatalf("no entry for %s", harness)
		}
	}
}
