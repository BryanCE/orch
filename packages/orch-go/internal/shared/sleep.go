// Package shared contains helpers shared across orch packages.
package shared

import (
	"context"
	"time"
)

// SleepWithin waits milliseconds, or returns the context error when ctx ends first.
func SleepWithin(ctx context.Context, milliseconds int64) error {
	timer := time.NewTimer(time.Duration(milliseconds) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
