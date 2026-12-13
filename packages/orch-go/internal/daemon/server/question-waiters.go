package server

import (
	"context"
	"sync"
	"time"
)

// QuestionWaiters holds goroutines waiting for question changes by agent.
type QuestionWaiters struct {
	mu      sync.Mutex
	waiting map[string]map[chan struct{}]struct{}
}

// NewQuestionWaiters constructs a set of question waiters.
func NewQuestionWaiters() *QuestionWaiters {
	return &QuestionWaiters{waiting: make(map[string]map[chan struct{}]struct{})}
}

// QuestionsChanged wakes every goroutine waiting for a question change by agent.
func (w *QuestionWaiters) QuestionsChanged(agentID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for ch := range w.waiting[agentID] {
		close(ch)
		delete(w.waiting[agentID], ch)
	}
	if len(w.waiting[agentID]) == 0 {
		delete(w.waiting, agentID)
	}
}

// NextQuestionChange waits for a write or the deadline, removing the registration on either path.
func (w *QuestionWaiters) NextQuestionChange(ctx context.Context, agentID string, wait time.Duration) error {
	ch := make(chan struct{})
	w.mu.Lock()
	if w.waiting[agentID] == nil {
		w.waiting[agentID] = make(map[chan struct{}]struct{})
	}
	w.waiting[agentID][ch] = struct{}{}
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		delete(w.waiting[agentID], ch)
		if len(w.waiting[agentID]) == 0 {
			delete(w.waiting, agentID)
		}
		w.mu.Unlock()
	}()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ch:
		return nil
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
