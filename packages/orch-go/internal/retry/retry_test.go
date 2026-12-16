package retry_test

import (
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/retry.ts") {
		policy := types.RetryPolicy{Attempts: 3, DelayMs: 2, Backoff: 2, Retryable: retry.EachError}
		switch call.Fn {
		case "retryingSync":
			label := parity.Arg[string](t, call, 0)
			if len(call.Args) == 3 {
				value := parity.Arg[int](t, call, 1)
				policy.Attempts = int64(parity.Arg[int](t, call, 2))
				got, err := retry.RetryingSync(label, func() (int, error) { return value, nil }, policy, retry.Options[int]{Sleep: func(float64) {}})
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, got)
			} else {
				policy.Attempts = int64(parity.Arg[int](t, call, 1))
				_, err := retry.RetryingSync[int](label, func() (int, error) { return 0, errors.New("failed") }, policy, retry.Options[int]{Sleep: func(float64) {}})
				parity.SameError(t, call, err)
			}
		case "retryingAsync":
			label := parity.Arg[string](t, call, 0)
			if len(call.Args) == 2 && call.Result[0] != '{' { // success case has a numeric result
				value := parity.Arg[int](t, call, 1)
				got, err := retry.RetryingSync(label, func() (int, error) { return value, nil }, policy, retry.Options[int]{Sleep: func(float64) {}})
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, got)
			} else {
				policy.Attempts = int64(parity.Arg[int](t, call, 1))
				_, err := retry.RetryingSync[int](label, func() (int, error) { return 0, errors.New("failed") }, policy, retry.Options[int]{Sleep: func(float64) {}})
				parity.SameError(t, call, err)
			}
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
