package links

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestNormalizeControlTargetParity(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/control/normalize-target.ts", dir)
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, call := range calls {
		if call.Fn != "normalizeControlTarget" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		got, err := NormalizeControlTarget(ctx, db, presence.NewBook(func(error) {}), parity.Arg[string](t, call, 1))
		if err != nil {
			parity.Same(t, call, err)
		} else {
			parity.Same(t, call, got)
		}
	}
}
