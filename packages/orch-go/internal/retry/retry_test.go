package retry_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRetryingSyncRunsOnceWhenConfiguredWithZeroAttempts(t *testing.T) {
	attempts := 0
	got, err := retry.RetryingSync(context.Background(), "work", func() (string, error) {
		attempts++
		return "ok", nil
	}, retry.NewPolicy(types.RetryPolicy{Attempts: 0}), retry.Options[string]{})
	if err != nil || got != "ok" || attempts != 1 {
		t.Fatalf("RetryingSync() = %q, %v after %d attempts; want ok, nil after 1", got, err, attempts)
	}
}

func TestWaitMsBackoff(t *testing.T) {
	policy := types.RetryPolicy{DelayMs: 25, Backoff: 2}
	for attempt, want := range []float64{25, 50, 100} {
		if got := retry.XwaitMs(policy, int64(attempt)); got != want {
			t.Errorf("waitMs(%d) = %v, want %v", attempt, got, want)
		}
	}
}
