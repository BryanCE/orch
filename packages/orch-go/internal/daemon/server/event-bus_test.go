package server

import (
	"encoding/json"
	"sync/atomic"
	"testing"
)

func TestEventBusEmitAndUnsubscribe(t *testing.T) {
	bus := CreateEventBus(nil)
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

func TestEventBusContainsHandlerPanic(t *testing.T) {
	bus := CreateEventBus(nil)
	bus.On(func(json.RawMessage) { panic("failure") })
	bus.Emit(json.RawMessage(`{}`))
}
