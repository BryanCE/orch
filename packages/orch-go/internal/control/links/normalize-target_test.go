package links_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
)

func TestNormalizeControlTargetParity(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/control/normalize-target.ts", dir)
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	for _, call := range calls {
		if call.Fn != "normalizeControlTarget" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		got, err := links.NormalizeControlTarget(ctx, db, presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), parity.Arg[string](t, call, 1))
		if err != nil {
			parity.SameError(t, call, err)
		} else {
			parity.Same(t, call, got)
		}
	}
}
