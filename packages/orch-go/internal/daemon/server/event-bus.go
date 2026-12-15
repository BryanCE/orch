package server

import (
	"encoding/json"
	"sync"
)

// eventBus publishes notifications to registered handlers.
type eventBus struct {
	mu       sync.RWMutex
	handlers map[uint64]func(json.RawMessage)
	nextID   uint64
}

// createEventBus constructs an event bus.
func createEventBus() *eventBus {
	return &eventBus{handlers: make(map[uint64]func(json.RawMessage))}
}

// On registers a handler and returns a function that removes it.
func (b *eventBus) On(handler func(json.RawMessage)) func() {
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
func (b *eventBus) Emit(event json.RawMessage) {
	b.mu.RLock()
	handlers := make([]func(json.RawMessage), 0, len(b.handlers))
	for _, handler := range b.handlers {
		handlers = append(handlers, handler)
	}
	b.mu.RUnlock()
	for _, handler := range handlers {
		handler(event)
	}
}
