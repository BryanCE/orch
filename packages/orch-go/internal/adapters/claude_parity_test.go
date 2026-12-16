package adapters_test

import (
	"testing"
)

// TestClaudeAdapterParity checks the Claude adapter's launch commands without an install file, its
// lifecycle text, thinking flags and model parsing against claude.ts.

// sameArgv compares a launch's argv, or its error, with the recorded TypeScript call.

// mustArgv fails the test when a launch fails and returns its argv otherwise.
func mustArgv(t *testing.T) func([]string, error) []string {
	return func(argv []string, err error) []string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return argv
	}
}
