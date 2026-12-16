package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"testing"
	"time"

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
	state.Services.Logger = logtest.Discard{}
	state.Hosts = link.NewHostLinks(ctx, state.Directory, state.Store.Get(), func() types.GlobalSettings { return types.GlobalSettings{} }, logtest.Discard{}, func() time.Time { return time.UnixMilli(0) }, nil, nil, nil)
	t.Cleanup(state.Hosts.CloseAll)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkHost":
				params := parity.Arg[wire.HostCheckParams](t, call, 0)
				got, err := handlers.CheckHost(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "forgetHost":
				params := parity.Arg[wire.HostForgetParams](t, call, 0)
				got, err := handlers.ForgetHost(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "readAgentAnywhere":
				params := parity.Arg[wire.AgentReadParams](t, call, 0)
				got, err := handlers.ReadAgentAnywhere(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "atAgentHost":
				key := parity.Arg[string](t, call, 0)
				got, err := handlers.AtAgentHost[string](ctx, state, key, handlers.XAgentHostActs[string]{
					Here: func(_ context.Context, agent types.HereAgent) (string, error) { return string(agent.ID), nil },
					There: func(_ context.Context, _ *link.HostLink, _ types.LinkedHost) (string, error) {
						return "unreachable", nil
					},
				})
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
