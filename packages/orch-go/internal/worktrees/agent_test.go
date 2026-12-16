package worktrees_test

import (
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// makeRepository returns a directory that holds a .git directory, which is all a repository check needs.
func makeRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

// agentGit answers the git commands of an agent launch: the checkout is on main, root is the checkout's top,
// and `git branch --list` answers branchList.
func agentGit(root, branchList string) *run.Recorder {
	return &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		switch command.Args[2] {
		case "branch":
			if command.Args[3] == "--show-current" {
				return []byte("main\n"), nil
			}
			return []byte(branchList), nil
		case "rev-parse":
			return []byte(root + "\n"), nil
		}
		return nil, nil
	}}
}

// TestCreateAgentWorktreeForksOffCheckout checks that a new worktree is forked off the checkout's branch under
// the agent's name, and that the agent starts in it.
func TestCreateAgentWorktreeForksOffCheckout(t *testing.T) {
	root := makeRepository(t)
	recorder := agentGit(root, "")
	config := types.WorktreeConfig{Provider: orchd.Git, BranchPrefix: "orch/", Directory: ".orch-worktrees", TimeoutMs: 1000}
	intent := worktrees.WorktreeIntent{Provider: orchd.Git, Config: config}
	placed, err := worktrees.CreateAgentWorktree(t.Context(), os.Getenv, intent, root, "agent-a", worktrees.RunWorktreeCommand(t.Context(), recorder.Run), recorder.Run)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".orch-worktrees", "agent-a")
	if placed.Cwd != path || placed.Worktree.Path != path || placed.Worktree.Branch != "orch/agent-a" || placed.Worktree.Base != "main" || placed.Worktree.Provider != orchd.Git {
		t.Fatalf("placed %+v", placed)
	}
	want := []string{"-C", root, "worktree", "add", "-b", "orch/agent-a", path, "main"}
	for _, call := range recorder.Calls {
		if slices.Equal(call.Args, want) {
			return
		}
	}
	t.Fatalf("no worktree add %v among %v", want, recorder.Calls)
}

// TestCreateAgentWorktreeRefusesLeftOverBranch checks that a branch of this name from an earlier agent is
// refused, with the message that says what to do.
func TestCreateAgentWorktreeRefusesLeftOverBranch(t *testing.T) {
	root := makeRepository(t)
	recorder := agentGit(root, "  orch/agent-a\n")
	config := types.WorktreeConfig{Provider: orchd.Git, BranchPrefix: "orch/", Directory: ".orch-worktrees", TimeoutMs: 1000}
	intent := worktrees.WorktreeIntent{Provider: orchd.Git, Config: config}
	_, err := worktrees.CreateAgentWorktree(t.Context(), os.Getenv, intent, root, "agent-a", worktrees.RunWorktreeCommand(t.Context(), recorder.Run), recorder.Run)
	want := "Branch orch/agent-a is left over from an earlier agent. Land it with 'orch review', clear it with 'orch clean --worktrees', or use another name."
	if err == nil || err.Error() != want {
		t.Fatalf("left-over branch: %v", err)
	}
}

// TestDiscardFreshWorktreeWarnsWhenRemoveFails checks that a worktree that cannot be removed is reported, not raised.
func TestDiscardFreshWorktreeWarnsWhenRemoveFails(t *testing.T) {
	root := makeRepository(t)
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		if command.Args[2] == "worktree" {
			return nil, errors.New("busy")
		}
		return nil, nil
	}}
	worktree := types.AgentWorktree{Path: root, Branch: "orch/agent-a", Base: "main", Provider: orchd.Git}
	config := types.WorktreeConfig{Provider: orchd.Git, BranchPrefix: "orch/", Directory: ".orch-worktrees", TimeoutMs: 1000}
	var warnings []string
	worktrees.DiscardFreshWorktree(t.Context(), os.Getenv, worktree, config, func(message string) { warnings = append(warnings, message) }, recorder.Run)
	want := []string{"could not remove " + root + ": busy"}
	if !slices.Equal(warnings, want) {
		t.Fatalf("warnings %v, want %v", warnings, want)
	}
}

// TestListAgentWorktreesKeepsPrefix checks that only the worktrees on a branch under the prefix are listed.
func TestListAgentWorktreesKeepsPrefix(t *testing.T) {
	porcelain := "worktree /repo\nHEAD a\nbranch refs/heads/main\n\nworktree /repo/.orch-worktrees/agent-a\nHEAD b\nbranch refs/heads/orch/agent-a\n\nworktree /repo/detached\nHEAD c\ndetached\n"
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) { return []byte(porcelain), nil }}
	got, err := worktrees.ListAgentWorktrees(t.Context(), "/repo", "orch/", recorder.Run)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/repo/.orch-worktrees/agent-a"}
	if !slices.Equal(got, want) {
		t.Fatalf("listed %v, want %v", got, want)
	}
}
