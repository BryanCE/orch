package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestCloseTargetsSignature(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, wire.CloseTargetsParams) (wire.CloseTargetsResult, error) = CloseTargets
}
