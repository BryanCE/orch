package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestMachineHandlersBuildsEveryMethod(t *testing.T) {
	set := handlers.MachineHandlers(&server.DaemonState{}, launch.HostFacts{Os: orchd.HostOsLinux})
	if set.Doctor == nil || set.SetupPrerequisites == nil || set.SetupInstall == nil || set.SetupIntegrate == nil ||
		set.NotifierProbe == nil || set.PlexersAvailable == nil || set.NotifyTestMethod == nil {
		t.Error("a machine method has no handler")
	}
}

func TestNotifierProbeRefusesChainedHost(t *testing.T) {
	set := handlers.MachineHandlers(&server.DaemonState{}, launch.HostFacts{Os: orchd.HostOsLinux})
	peer := orchd.HostId("near")
	host := "far"
	_, err := set.NotifierProbe(context.Background(), wire.NotifierProbeParams{Host: orchd.Some(host)}, nil, types.RpcRequestContext{Peer: orchd.Some(peer)})
	if err == nil {
		t.Error("notifier-probe accepted a chained host")
	}
}
