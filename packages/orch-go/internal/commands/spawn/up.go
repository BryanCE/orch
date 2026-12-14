package spawn

import (
	"context"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AgentCameUp holds one agent-wait until the agent comes up by its start-up signal, and reports whether it did. orchd
// holds the request until the agent comes up or the attach limit passes. A request that fails, or an orchd that cannot
// be reached, counts as not up. An error is a settings read that failed.
func AgentCameUp(ctx context.Context, services types.DaemonClient, key string, startup orchd.StartupSignal) (bool, error) {
	settings, err := services.Settings.Current()
	if err != nil {
		return false, err
	}
	hostTimeoutMs, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return false, err
	}
	var until orchd.WaitUntil
	if err := until.FromWaitUntil1(orchd.WaitUntilUp{Kind: orchd.WaitUntil1KindUp, Startup: startup}); err != nil {
		return false, err
	}
	timeoutMs := settings.Timeouts.SpawnAttachMS
	waited, err := client.RpcCall[wire.AgentWaitResult](ctx, string(services.OrchDir), "agent-wait", map[string]any{
		"caller": identity.CallerCredential(os.Getenv), "target": key, "until": until, "timeoutMs": timeoutMs,
	}, timeoutMs+hostTimeoutMs)
	return err == nil && waited.Reached, nil
}
