package authority_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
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
		holder := parity.Arg[orchd.Optional[string]](t, call, 2)
		got, err := authority.CallerOwns(ctx, db, credential, types.AgentId(agentID), holder)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	}
}
