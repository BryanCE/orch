package self_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
)

func TestCallerSelfParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/self.ts", t.TempDir()) {
		if call.Fn != "callerSelf" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		got, err := self.CallerSelf(ctx, db, presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), parity.Arg[self.CallerSelfParams](t, call, 0))
		if err != nil {
			parity.SameError(t, call, err)
			continue
		}
		parity.Same(t, call, got)
	}
}
