package adapters

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAdapterRegistryOrderAndLookup(t *testing.T) {
	registered := AllAdapters("", nil, nil)
	want := []orchd.AdapterId{orchd.Pi, orchd.Omp, orchd.Codex, orchd.Claude, orchd.Opencode}
	if len(registered) != len(want) {
		t.Fatalf("AllAdapters() returned %d adapters, want %d", len(registered), len(want))
	}
	for i, adapter := range registered {
		if adapter.Id != want[i] {
			t.Errorf("adapter %d id = %q, want %q", i, adapter.Id, want[i])
		}
		found, ok := GetAdapter(want[i], "", nil, nil)
		if !ok || found == nil || found.Id != want[i] {
			t.Errorf("GetAdapter(%q) = %v, %t", want[i], found, ok)
		}
	}
	if found, ok := GetAdapter(orchd.AdapterId("unknown"), "", nil, nil); ok || found != nil {
		t.Fatalf("GetAdapter(unknown) = %v, %t; want nil, false", found, ok)
	}
}

func TestResolveAdapterUnknownError(t *testing.T) {
	_, err := ResolveAdapter(types.AdapterId("unknown"), "", nil, nil)
	want := `Unknown adapter "unknown". Supported adapters: pi, omp, codex, claude, opencode.`
	if err == nil || err.Error() != want {
		t.Fatalf("ResolveAdapter error = %v, want %q", err, want)
	}
}
