package server

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEventBusParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/event-bus.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "CreateEventBus":
				parity.Same(t, call, createEventBus(nil))
			case "Emit":
				bus := createEventBus(nil)
				bus.On(func(json.RawMessage) {})
				bus.Emit(parity.Arg[json.RawMessage](t, call, 0))
				parity.Same(t, call, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
