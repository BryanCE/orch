package worktrees_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// registryDescription is what a parity case of the registry returns: the provider's identity, its
// unavailable reason, and what its create returned and ran.
type registryDescription struct {
	ID                  types.WorktreeProviderId `json:"id"`
	RepositoryDirectory *string                  `json:"repositoryDirectory"`
	Unavailable         *string                  `json:"unavailable"`
	Path                string                   `json:"path"`
	Commands            []ranCommand             `json:"commands"`
}

func TestWorktreeProviderParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/worktrees/registry.ts") {
		id := parity.Arg[types.WorktreeProviderId](t, call, 0)
		config := parity.Arg[types.WorktreeConfig](t, call, 1)
		reply := parity.Arg[string](t, call, 2)
		name := parity.Arg[string](t, call, 3)
		ran := []ranCommand{}
		provider, err := worktrees.WorktreeProvider(os.Getenv, id, config, fakeExec(reply, &ran))
		if err != nil {
			parity.SameError(t, call, err)
			continue
		}
		path, err := provider.Create(types.WorktreeCreateRequest{From: "/repo/checkout", Root: "/repo", Name: name, Branch: "orch/" + name, Base: "main"})
		if err != nil {
			parity.SameError(t, call, err)
			continue
		}
		parity.Same(t, call, registryDescription{
			ID:                  provider.ID(),
			RepositoryDirectory: provider.RepositoryDirectory(),
			Unavailable:         provider.Unavailable(),
			Path:                path,
			Commands:            ran,
		})
	}
}

// TestWorktreeProviderUnknownID checks that an id no provider has is an error, not a provider.
func TestWorktreeProviderUnknownID(t *testing.T) {
	ran := []ranCommand{}
	if _, err := worktrees.WorktreeProvider(os.Getenv, orchd.WorktreeProvider("hg"), types.WorktreeConfig{}, fakeExec("", &ran)); err == nil {
		t.Fatal("an unknown provider id gave a provider")
	}
}
