// Package server contains daemon server helpers.
package server

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type receipt struct {
	outcome chan receiptResult
	at      float64
}
type receiptResult struct {
	value json.RawMessage
	err   error
}

// Receipts remembers the first outcome for each request id.
type Receipts struct {
	mu    sync.Mutex
	taken map[string]receipt
	ttl   func() float64
	now   func() time.Time
}

// NewReceipts constructs a receipt cache with its TTL and clock.
func NewReceipts(ttl func() float64, now func() time.Time) *Receipts {
	return &Receipts{taken: map[string]receipt{}, ttl: ttl, now: now}
}

// Once runs a request once and returns its first outcome on repeats.
func (r *Receipts) Once(id string, run func() (json.RawMessage, error)) (json.RawMessage, error) {
	at, ttl := types.Millis(r.now()), r.ttl()
	r.mu.Lock()
	for key, item := range r.taken {
		if at-item.at <= ttl {
			continue
		}
		delete(r.taken, key)
	}
	if prior, ok := r.taken[id]; ok {
		r.mu.Unlock()
		result := <-prior.outcome
		return result.value, result.err
	}
	item := receipt{outcome: make(chan receiptResult, 1), at: at}
	r.taken[id] = item
	r.mu.Unlock()
	value, err := run()
	item.outcome <- receiptResult{value: value, err: err}
	close(item.outcome)
	return value, err
}
