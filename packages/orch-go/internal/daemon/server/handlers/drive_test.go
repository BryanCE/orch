package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDriveHandlersHaveTheirSignatures(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, wire.AbortParams) (wire.AbortResult, error) = handlers.AbortAnywhere
	var _ func(context.Context, *server.DaemonState, wire.AgentClosedParams) (wire.AgentClosedResult, error) = handlers.CloseAnywhere
	var _ func(context.Context, *server.DaemonState, wire.PeerDriveParams, types.RpcRequestContext) (wire.PeerDriveResult, error) = handlers.PeerDrive
}

func TestPeerDriveRefusesANonPeer(t *testing.T) {
	_, err := handlers.RequireOriginPeer(context.Background(), nil, types.RpcRequestContext{}, "k")
	if err == nil {
		t.Fatal("a request with no peer must be refused before any drive")
	}
}
