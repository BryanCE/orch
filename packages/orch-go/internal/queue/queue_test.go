package queue_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
)

// queueParityCase runs one recorded parity call against the queue store.

// queueParityCases maps each recorded parity function name to the queue call it checks.

func TestStaleTaskAge(t *testing.T) {
	if queue.StaleTaskAgeMs != int64(24*time.Hour/time.Millisecond) {
		t.Fatalf("stale age = %d", queue.StaleTaskAgeMs)
	}
}
