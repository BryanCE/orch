package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestMachineHandlersBuildsEveryMethod(t *testing.T) {
	set := MachineHandlers(&server.DaemonState{})
	if set.Doctor == nil || set.SetupPrerequisites == nil || set.SetupInstall == nil || set.SetupIntegrate == nil ||
		set.NotifierProbe == nil || set.PlexersAvailable == nil || set.NotifyTestMethod == nil {
		t.Error("a machine method has no handler")
	}
}

func TestNotifierProbeRefusesChainedHost(t *testing.T) {
	set := MachineHandlers(&server.DaemonState{})
	peer := types.HostId("near")
	host := "far"
	_, err := set.NotifierProbe(context.Background(), wire.NotifierProbeParams{Host: &host}, nil, types.RpcRequestContext{Peer: &peer})
	if err == nil {
		t.Error("notifier-probe accepted a chained host")
	}
}

func TestCurrentInstallNilWhenUnreadable(t *testing.T) {
	if currentInstall(nil) != nil {
		t.Error("an unreadable file produced install settings")
	}
	if currentInstall(&types.OrchSettings{}) == nil {
		t.Error("a readable file produced no install settings")
	}
}
