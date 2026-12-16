package client_test

import (
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
)

// scenarioArg is the case a socket parity call runs in, as the TypeScript script records it: the orch dir it names
// with the <dir> placeholder, the fake it serves, and the files it starts with.

// setUp makes the case's orch dir with its files and starts the fake the case serves, if any. It returns the orch dir.

// sentOf returns the request lines a fake was sent, then closes it. A case with no fake was sent none.

// withSent is one async case's recorded result: what the call returned, and the request lines the fake was sent.

// outcome is what a call that returns undefined in TypeScript records: nothing when the call found no answer, else its
// value.
func outcome[T any](value T, err error) any {
	if errors.Is(err, client.ErrNoAnswer) {
		return nil
	}
	if err != nil {
		return map[string]string{"error": err.Error()}
	}
	return value
}

// inBase puts the temporary directory back where the <dir> placeholder stands in a recorded value.

// sameScrubbed checks got against the recorded result after the temporary directory's path is replaced with <dir>,
// the placeholder the TypeScript script wrote in its place. The path is replaced in its JSON form, where a Windows
// path's backslashes are doubled.
