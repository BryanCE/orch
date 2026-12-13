package server

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// EventBus publishes notifications to registered handlers.
type EventBus struct {
	mu       sync.RWMutex
	handlers map[uint64]func(json.RawMessage)
	nextID   uint64
	logger   types.Logger
}

// CreateEventBus constructs an event bus.
func CreateEventBus(logger types.Logger) *EventBus {
	return &EventBus{handlers: make(map[uint64]func(json.RawMessage)), logger: logger}
}

// On registers a handler and returns a function that removes it.
func (b *EventBus) On(handler func(json.RawMessage)) func() {
	b.mu.Lock()
	id := b.nextID
	b.nextID++
	b.handlers[id] = handler
	b.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			delete(b.handlers, id)
			b.mu.Unlock()
		})
	}
}

// Emit publishes an event to every registered handler.
func (b *EventBus) Emit(event json.RawMessage) {
	b.mu.RLock()
	handlers := make([]func(json.RawMessage), 0, len(b.handlers))
	for _, handler := range b.handlers {
		handlers = append(handlers, handler)
	}
	b.mu.RUnlock()
	for _, handler := range handlers {
		invokeEventHandler(b.logger, handler, event)
	}
}

func invokeEventHandler(logger types.Logger, handler func(json.RawMessage), event json.RawMessage) {
	defer func() {
		if recovered := recover(); recovered != nil && logger != nil {
			encoded, _ := json.Marshal(fmt.Sprint(recovered))
			logger.Warn("events.handler-failed", map[string]types.LogValue{"error": types.LogValue(encoded)}, nil)
		}
	}()
	handler(event)
}
