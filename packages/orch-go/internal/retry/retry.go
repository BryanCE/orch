// Package retry retries synchronous and asynchronous operations according to a policy.
package retry

import (
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// Options configures retry behavior.
type Options[T any] struct {
	Sleep         func(float64)
	RetryOnResult func(T) bool
}

// EachError says every error is retryable.
func EachError(error) bool { return true }

func waitMs(policy types.RetryPolicy, attempt int64) float64 {
	return float64(policy.DelayMs) * pow(policy.Backoff, attempt)
}

func pow(value float64, exponent int64) float64 {
	result := 1.0
	for range exponent {
		result *= value
	}
	return result
}

func exhausted(label string, policy types.RetryPolicy, last error) error {
	return fmt.Errorf("%s failed after %d attempts: %s", label, policy.Attempts, util.ErrorMessage(last))
}

// RetryingSync reattempts a synchronous operation until it succeeds or the policy runs out, then returns an error.
func RetryingSync[T any](label string, operation func() (T, error), policy types.RetryPolicy, options Options[T]) (T, error) {
	var zero T
	var last error
	sleep := options.Sleep
	if sleep == nil {
		sleep = func(ms float64) {
			if ms > 0 {
				time.Sleep(time.Duration(ms * float64(time.Millisecond)))
			}
		}
	}
	for attempt := int64(0); attempt < policy.Attempts; attempt++ {
		value, err := operation()
		if err == nil {
			if options.RetryOnResult == nil || !options.RetryOnResult(value) || attempt >= policy.Attempts-1 {
				return value, nil
			}
		} else {
			last = err
			if !policy.Retryable(err) {
				return zero, err
			}
			if attempt < policy.Attempts-1 {
				sleep(waitMs(policy, attempt))
				continue
			}
		}
		if err == nil && attempt < policy.Attempts-1 {
			sleep(waitMs(policy, attempt))
		}
	}
	return zero, exhausted(label, policy, last)
}

// RetryingAsync reattempts an operation until it succeeds or the policy runs out, then returns an error.
func RetryingAsync[T any](label string, operation func() (T, error), policy types.RetryPolicy, options Options[T]) (T, error) {
	return RetryingSync(label, operation, policy, options)
}
