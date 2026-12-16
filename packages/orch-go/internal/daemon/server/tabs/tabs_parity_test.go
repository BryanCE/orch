package tabs_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/tabs"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type parityTabHome struct {
	types.GroupHomeRole[types.BackendHandle]
	groups []orchd.BackendGroup
}

func (h parityTabHome) List(context.Context) ([]orchd.BackendGroup, error) {
	return h.groups, nil
}

type parityTabBackend struct {
	types.Backend[types.BackendHandle]
}

func (parityTabBackend) ID() types.BackendId { return "headless" }

func TestResolveTabForParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/tabs.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	state.Services.Logger = logtest.Discard{}
	first := "First"
	shared := "Shared"
	home := parityTabHome{groups: []orchd.BackendGroup{
		{Id: "tab-id", Label: orchd.Some(first)},
		{Id: "first-shared", Label: orchd.Some(shared)},
		{Id: "second-shared", Label: orchd.Some(shared)},
	}}
	backend := parityTabBackend{}
	launch := "lead"
	caller := &orchd.Caller{Launch: orchd.Some(launch), Pid: 1}
	for _, call := range calls {
		t.Run(call.Fn+"/"+parity.Arg[string](t, call, 0), func(t *testing.T) {
			switch call.Fn {
			case "resolveTabFor":
				target := parity.Arg[string](t, call, 0)
				got, err := tabs.ResolveTabFor(ctx, state, backend, home, caller, target)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
