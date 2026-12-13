package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRefusal(t *testing.T) {
	ruling, err := refusalRuling("because")
	if err != nil {
		t.Fatal(err)
	}
	refused, err := ruling.AsRefuse()
	if err != nil || refused.Reason != "because" {
		t.Fatalf("got %+v %v", refused, err)
	}
}

func TestLockedRulingWithNoLockedCommands(t *testing.T) {
	ruling, err := lockedRuling(types.OrchSettings{}, shellCall{command: "bun test"})
	if err != nil || ruling != nil {
		t.Fatalf("no locked commands means no lock ruling, got %v %v", ruling, err)
	}
}

func TestGateToolCallSignature(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, types.OrchSettings, wire.ToolGateParams) (wire.ToolGateResult, error) = GateToolCall
}
