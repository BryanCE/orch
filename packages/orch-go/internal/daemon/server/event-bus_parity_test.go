package server_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEventBusParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/event-bus.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "CreateEventBus":
				parity.Same(t, call, server.CreateEventBus())
			case "Emit":
				bus := server.CreateEventBus()
				bus.On(func(json.RawMessage) {})
				bus.Emit(parity.Arg[json.RawMessage](t, call, 0))
				parity.Same(t, call, json.RawMessage("null"))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
