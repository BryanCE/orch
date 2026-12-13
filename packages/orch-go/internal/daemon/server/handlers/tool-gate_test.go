package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRefusal(t *testing.T) {
	ruling := refusal("because")
	if ruling.Ruling != "refuse" || ruling.Reason == nil || *ruling.Reason != "because" {
		t.Fatalf("got %v", ruling)
	}
}

func TestLockedRulingWithNoLockedCommands(t *testing.T) {
	ruling, err := lockedRuling(types.OrchSettings{}, shellCall{command: "bun test"})
	if err != nil || ruling != nil {
		t.Fatalf("no locked commands means no lock ruling, got %v %v", ruling, err)
	}
}

func TestGateToolCallSignature(t *testing.T) {
	var _ func(context.Context, types.OrchDir, *store.Store, types.OrchSettings, wire.ToolGateParams) (wire.ToolGateResult, error) = GateToolCall
}
