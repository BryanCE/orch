package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

const spaceRowsParityScript = "scripts/parity/store/space-rows.ts"

func TestSpaceRowsParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, spaceRowsParityScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareSpaceCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := written.InsertSpace(ctx, "space-a", "alpha", "", 11); err != nil {
		t.Fatal(err)
	}
	if err := written.InsertSpace(ctx, "space-b", "beta", "missing-agent", 12); err != nil {
		t.Fatal(err)
	}
	if err := written.RenameSpaceRow(ctx, "space-a", "renamed"); err != nil {
		t.Fatal(err)
	}
	if err := written.DeleteSpaceRow(ctx, "space-b"); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	requireParityCalls(t, calls, parity.Calls(t, spaceRowsParityScript, fresh, "--read-only"))
}

func compareSpaceCalls(t *testing.T, s *store.Store, calls []parity.Call) {
	t.Helper()
	ctx := t.Context()
	for _, call := range calls {
		switch call.Fn {
		case "listSpaces":
			got, err := s.ListSpaces(ctx)
			sameOrError(t, call, got, err)
		case "findSpace":
			got, err := s.FindSpace(ctx, parity.Arg[string](t, call, 0))
			sameOrError(t, call, got, err)
		case "spaceNameTaken":
			got, err := s.SpaceNameTaken(ctx, parity.Arg[string](t, call, 0), nil)
			sameOrError(t, call, got, err)
		case "spaceOccupied":
			got, err := s.SpaceOccupied(ctx, parity.Arg[string](t, call, 0))
			sameOrError(t, call, got, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
