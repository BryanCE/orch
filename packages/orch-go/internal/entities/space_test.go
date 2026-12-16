package entities_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestSpaceParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, call := range parity.Calls(t, "scripts/parity/entities/space.ts", dir) {
		switch call.Fn {
		case "entitySpace":
			entity := parity.Arg[orchd.Entity](t, call, 0)
			got, err := entities.EntitySpace(ctx, db, entity)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "scopeEntitiesToSpaceFor":
			credential := parity.Arg[orchd.Caller](t, call, 0)
			rows := parity.Arg[[]orchd.Entity](t, call, 1)
			all := parity.Arg[bool](t, call, 2)
			got, err := entities.ScopeEntitiesToSpaceFor(ctx, db, credential, rows, all)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
