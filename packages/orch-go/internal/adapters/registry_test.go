package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAdapterRegistryOrderAndLookup(t *testing.T) {
	registered := adapters.AllAdapters("", nil)
	want := []orchd.AdapterId{orchd.Pi, orchd.Omp, orchd.Codex, orchd.Claude, orchd.Opencode}
	if len(registered) != len(want) {
		t.Fatalf("AllAdapters() returned %d adapters, want %d", len(registered), len(want))
	}
	for i, adapter := range registered {
		if adapter.Id != want[i] {
			t.Errorf("adapter %d id = %q, want %q", i, adapter.Id, want[i])
		}
		found, ok := adapters.GetAdapter(want[i], "", nil)
		if !ok || found == nil || found.Id != want[i] {
			t.Errorf("GetAdapter(%q) = %v, %t", want[i], found, ok)
		}
	}
	if found, ok := adapters.GetAdapter(orchd.AdapterId("unknown"), "", nil); ok || found != nil {
		t.Fatalf("GetAdapter(unknown) = %v, %t; want nil, false", found, ok)
	}
}

type fakeSettingsFile struct {
	path *string
}

func (f fakeSettingsFile) Sync(types.OrchDir, types.OrchSettings) (*string, error) {
	return f.path, nil
}

func TestAdapterSettingsFileRole(t *testing.T) {
	path := "/orch/settings.json"
	adapter := types.AgentAdapter{SettingsFile: fakeSettingsFile{path: &path}}
	written, err := adapter.SettingsFile.Sync(types.OrchDir("/orch"), types.OrchSettings{})
	if err != nil || written == nil || *written != path {
		t.Fatalf("settings file role = %v, %v; want %q, nil", written, err, path)
	}
}

func TestResolveAdapterUnknownError(t *testing.T) {
	_, err := adapters.ResolveAdapter(types.AdapterId("unknown"), "", nil)
	want := `Unknown adapter "unknown". Supported adapters: pi, omp, codex, claude, opencode.`
	if err == nil || err.Error() != want {
		t.Fatalf("ResolveAdapter error = %v, want %q", err, want)
	}
}
