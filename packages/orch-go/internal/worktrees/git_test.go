package worktrees_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestIncludedIgnoredParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/worktrees/git.ts") {
		var got []string
		switch call.Fn {
		case "includedIgnored":
			got = worktrees.IncludedIgnored(parity.Arg[[]string](t, call, 0), parity.Arg[[]string](t, call, 1))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
		parity.Same(t, call, got)
	}
}

// TestGitRemoveDiscardForces checks that a discard removes the worktree with --force and deletes the branch with -D.
func TestGitRemoveDiscardForces(t *testing.T) {
	config := types.WorktreeConfig{Provider: orchd.Git, Directory: ".orch-worktrees", TimeoutMs: 1000}
	ran := []ranCommand{}
	request := types.WorktreeRemoveRequest{Root: "/repo", Worktree: "/repo/.orch-worktrees/a", Branch: "orch/a", Discard: true}
	if err := worktrees.GitWorktrees(config, fakeExec("", &ran)).Remove(request); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"-C", "/repo", "worktree", "remove", "--force", "/repo/.orch-worktrees/a"},
		{"-C", "/repo", "branch", "-D", "orch/a"},
	}
	if len(ran) != len(want) {
		t.Fatalf("ran %d commands, want %d", len(ran), len(want))
	}
	for i := range want {
		if !slices.Equal(ran[i].Args, want[i]) {
			t.Fatalf("command %d: %v, want %v", i, ran[i].Args, want[i])
		}
	}
}

// TestGitCreateRefusesBadName checks that a name that is not one path element is refused before git runs.
func TestGitCreateRefusesBadName(t *testing.T) {
	config := types.WorktreeConfig{Provider: orchd.Git, Directory: ".orch-worktrees", TimeoutMs: 1000}
	ran := []ranCommand{}
	request := types.WorktreeCreateRequest{Root: "/repo", Name: "a/b", Branch: "orch/a/b", Base: "main"}
	_, err := worktrees.GitWorktrees(config, fakeExec("", &ran)).Create(request)
	if err == nil || err.Error() != "Invalid worktree name: a/b" {
		t.Fatalf("create with a slash: %v", err)
	}
	if len(ran) != 0 {
		t.Fatalf("git ran for a refused name: %v", ran)
	}
}
