package authority

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestCallerOwnsParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, call := range parity.Calls(t, "scripts/parity/policy/ownership.ts", dir) {
		credential := parity.Arg[orchd.Caller](t, call, 0)
		agentID := parity.Arg[string](t, call, 1)
		holder := orchd.OfPointer(parity.Arg[*string](t, call, 2))
		got, err := CallerOwns(ctx, db, credential, agentID, holder)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	}
}
