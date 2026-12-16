package placement_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// optionalArg decodes the argument at index into T, and gives T's zero value when the recorded call has
// no such argument. The parity recorder leaves an undefined argument out of the list, so a TypeScript
// call that passed undefined records fewer arguments.
func optionalArg[T any](t *testing.T, call parity.Call, index int) T {
	t.Helper()
	if index >= len(call.Args) {
		var zero T
		return zero
	}
	return parity.Arg[T](t, call, index)
}
