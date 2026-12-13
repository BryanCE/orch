package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDriveHandlersHaveTheirSignatures(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, wire.AbortParams) (wire.AbortResult, error) = AbortAnywhere
	var _ func(context.Context, *server.DaemonState, wire.AgentClosedParams) (wire.AgentClosedResult, error) = CloseAnywhere
	var _ func(context.Context, *server.DaemonState, wire.PeerDriveParams, types.RpcRequestContext) (wire.PeerDriveResult, error) = PeerDrive
}

func TestPeerDriveRefusesANonPeer(t *testing.T) {
	_, err := RequireOriginPeer(context.Background(), nil, types.RpcRequestContext{}, "k")
	if err == nil {
		t.Fatal("a request with no peer must be refused before any drive")
	}
}
