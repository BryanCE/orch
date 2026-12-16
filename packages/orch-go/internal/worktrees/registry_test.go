package worktrees_test

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// registryDescription is what a parity case of the registry returns: the provider's identity, its
// unavailable reason, and what its create returned and ran.

// TestWorktreeProviderUnknownID checks that an id no provider has is an error, not a provider.
func TestWorktreeProviderUnknownID(t *testing.T) {
	ran := []ranCommand{}
	if _, err := worktrees.WorktreeProvider(os.Getenv, orchd.WorktreeProvider("hg"), types.WorktreeConfig{}, fakeExec("", &ran)); err == nil {
		t.Fatal("an unknown provider id gave a provider")
	}
}
