package authority

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestCallerParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, call := range parity.Calls(t, "scripts/parity/policy/caller.ts", dir) {
		switch call.Fn {
		case "callerKindOf":
			credential := parity.Arg[orchd.Caller](t, call, 0)
			got, err := CallerKindOf(ctx, db, credential)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "requireOperator":
			credential := parity.Arg[orchd.Caller](t, call, 0)
			act := parity.Arg[string](t, call, 1)
			parity.Same(t, call, RequireOperator(ctx, db, credential, act))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
