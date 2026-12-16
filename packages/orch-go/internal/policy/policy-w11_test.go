package policy_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

func TestAvailableMemoryMbPositive(t *testing.T) {
	if policy.AvailableMemoryMb() <= 0 {
		t.Fatalf("AvailableMemoryMb() = %d, want positive", policy.AvailableMemoryMb())
	}
}

// swapEntrypoint returns recorded with the TypeScript entrypoint path replaced by the Go one. Both paths
// are escaped as JSON string contents first, so a Windows path's backslashes match the recorded text.

// The Go source tree holds no orch package, so name the TypeScript package the recorded calls ran in.

// The TypeScript side runs its own dist/bin/orch.js, and the Go side runs a sibling named orch. The two
// installs name different files for the CLI, so the recorded TypeScript path is replaced with the Go one.

// The command gate's cases hold this machine's paths, so that script is run here; the rest are read.

// w11Answers maps each TypeScript function the parity scripts call to the Go answer for one call.
