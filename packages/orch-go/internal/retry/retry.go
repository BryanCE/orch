// Package retry retries synchronous and asynchronous operations according to a policy.
package retry

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Options configures retry behavior.
type Options[T any] struct {
	RetryOnResult func(T) bool
}

// Policy configures retries. Its attempt count is always at least one.
type Policy struct {
	config types.RetryPolicy
}

// NewPolicy creates a retry policy. An attempt count below one means one attempt.
func NewPolicy(config types.RetryPolicy) Policy {
	if config.Attempts < 1 {
		config.Attempts = 1
	}
	return Policy{config: config}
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
	return fmt.Errorf("%s failed after %d attempts: %s", label, policy.Attempts, last.Error())
}

// RetryingSync reattempts a synchronous operation until it succeeds or the policy runs out, then returns an error.
func RetryingSync[T any](ctx context.Context, label string, operation func() (T, error), configured Policy, options Options[T]) (T, error) {
	var zero T
	var last error
	policy := NewPolicy(configured.config).config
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
				if ms := waitMs(policy, attempt); ms > 0 {
					if err := shared.SleepWithin(ctx, int64(ms)); err != nil {
						return zero, err
					}
				}
				continue
			}
		}
		if err == nil && attempt < policy.Attempts-1 {
			if ms := waitMs(policy, attempt); ms > 0 {
				if err := shared.SleepWithin(ctx, int64(ms)); err != nil {
					return zero, err
				}
			}
		}
	}
	return zero, exhausted(label, policy, last)
}
