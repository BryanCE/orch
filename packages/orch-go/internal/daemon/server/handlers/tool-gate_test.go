package handlers_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRefusal(t *testing.T) {
	ruling, err := handlers.XRefusalRuling("because")
	if err != nil {
		t.Fatal(err)
	}
	variant, err := ruling.Variant()
	if err != nil {
		t.Fatal(err)
	}
	switch refused := variant.(type) {
	case orchd.ToolGateResultRefuse:
		if refused.Reason != "because" {
			t.Fatalf("got %+v", refused)
		}
	case orchd.ToolGateResultLock, orchd.ToolGateResultRun:
		t.Fatalf("got %+v", variant)
	}
}

func TestLockedRulingWithNoLockedCommands(t *testing.T) {
	ruling, err := handlers.XLockedRuling(types.OrchSettings{}, handlers.NewShellCall("bun test"))
	if err != nil || ruling != nil {
		t.Fatalf("no locked commands means no lock ruling, got %v %v", ruling, err)
	}
}

func TestGateToolCallSignature(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, types.OrchSettings, wire.ToolGateParams) (wire.ToolGateResult, error) = handlers.GateToolCall
}
