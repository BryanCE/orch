package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHostParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/host.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	state.Services.Logger = cleanTestLogger{}
	state.Hosts = link.NewHostLinks(ctx, link.HostLinkDeps{
		OrchDir:  state.Directory,
		Store:    state.Store.Get(),
		Settings: func() types.GlobalSettings { return types.GlobalSettings{} },
		Logger:   cleanTestLogger{},
	})
	t.Cleanup(state.Hosts.CloseAll)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkHost":
				params := parity.Arg[wire.HostCheckParams](t, call, 0)
				got, err := CheckHost(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "forgetHost":
				params := parity.Arg[wire.HostForgetParams](t, call, 0)
				got, err := ForgetHost(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "atAgentHost":
				got, err := AtAgentHost[any](ctx, state, "ghost", AgentHostActs[any]{})
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
