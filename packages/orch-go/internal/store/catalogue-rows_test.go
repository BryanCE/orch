package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const catalogueRowsParityScript = "scripts/parity/store/catalogue-rows.ts"

func TestCatalogueRowsParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, catalogueRowsParityScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareCatalogueCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := written.ClearCatalogues(ctx); err != nil {
		t.Fatal(err)
	}
	if err := written.WriteCatalogue(ctx, "tool", types.StoredCatalogue{At: 10, Stdout: "catalogue"}); err != nil {
		t.Fatal(err)
	}
	if err := written.WriteCatalogue(ctx, "empty", types.StoredCatalogue{Binary: orchd.Some("x"), At: 11, Stdout: ""}); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	requireParityCalls(t, calls, parity.Calls(t, catalogueRowsParityScript, fresh, "--read-only"))
}

func compareCatalogueCalls(t *testing.T, s *store.Store, calls []parity.Call) {
	t.Helper()
	for _, call := range calls {
		switch call.Fn {
		case "readCatalogues":
			got, err := s.ReadCatalogues(t.Context())
			sameOrError(t, call, got, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
