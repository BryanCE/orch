package worktrees

import (
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type landError struct {
	message string
	cause   error
}

func (err landError) Error() string { return err.message }

func (err landError) Unwrap() error { return err.cause }

func landWithAbort(
	land func() (types.WorktreeLanding, error),
	abort func() error,
	failure func(error) string,
) (types.WorktreeLanding, error) {
	landing, err := land()
	if err == nil {
		return landing, nil
	}
	abortErr := abort()
	return "", landError{message: failure(err), cause: errors.Join(err, abortErr)}
}
