package self

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestCallerSelfParity(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/self.ts", t.TempDir()) {
		if call.Fn != "callerSelf" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		got, err := CallerSelf(ctx, db, presence.NewBook(func(error) {}), parity.Arg[CallerSelfParams](t, call, 0))
		if err != nil {
			parity.Same(t, call, err)
			continue
		}
		parity.Same(t, call, got)
	}
}
