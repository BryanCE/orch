package adapters

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestAdapterRegistryOrderAndLookup(t *testing.T) {
	registered := AllAdapters("", nil)
	want := []orchd.AdapterId{orchd.Pi, orchd.Omp, orchd.Codex, orchd.Claude, orchd.Opencode}
	if len(registered) != len(want) {
		t.Fatalf("AllAdapters() returned %d adapters, want %d", len(registered), len(want))
	}
	for i, adapter := range registered {
		if adapter.Id != want[i] {
			t.Errorf("adapter %d id = %q, want %q", i, adapter.Id, want[i])
		}
		found, ok := GetAdapter(string(want[i]), "", nil)
		if !ok || found == nil || found.Id != want[i] {
			t.Errorf("GetAdapter(%q) = %v, %t", want[i], found, ok)
		}
	}
	if found, ok := GetAdapter("unknown", "", nil); ok || found != nil {
		t.Fatalf("GetAdapter(unknown) = %v, %t; want nil, false", found, ok)
	}
}

func TestResolveAdapterUnknownError(t *testing.T) {
	_, err := ResolveAdapter("unknown", "", nil)
	want := `Unknown adapter "unknown". Supported adapters: pi, omp, codex, claude, opencode.`
	if err == nil || err.Error() != want {
		t.Fatalf("ResolveAdapter error = %v, want %q", err, want)
	}
}
