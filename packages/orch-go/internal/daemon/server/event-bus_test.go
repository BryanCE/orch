package server_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"sync/atomic"
	"testing"
)

func TestEventBusEmitAndUnsubscribe(t *testing.T) {
	bus := server.CreateEventBus()
	var first, second atomic.Int32
	remove := bus.On(func(json.RawMessage) { first.Add(1) })
	bus.On(func(json.RawMessage) { second.Add(1) })
	bus.Emit(json.RawMessage(`{"type":"event"}`))
	remove()
	bus.Emit(json.RawMessage(`{"type":"event"}`))
	if first.Load() != 1 || second.Load() != 2 {
		t.Fatalf("handler counts = %d, %d", first.Load(), second.Load())
	}
}

func TestEventBusPropagatesHandlerPanic(t *testing.T) {
	bus := server.CreateEventBus()
	bus.On(func(json.RawMessage) { panic("failure") })
	defer func() {
		if recover() == nil {
			t.Fatal("handler panic was swallowed")
		}
	}()
	bus.Emit(json.RawMessage(`{}`))
}
