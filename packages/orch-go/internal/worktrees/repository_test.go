package worktrees_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

func TestRepositoryRoots(t *testing.T) {
	root := t.TempDir()
	if got, err := worktrees.RepositoryRootOf(root); err != nil || got.Set {
		t.Fatalf("outside repository: %v, %v", got, err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := worktrees.RepositoryCommonRoot(root)
	if err != nil || got != root {
		t.Fatalf("root %q, %v", got, err)
	}
}

// recordedGit returns a runner that answers every git command with reply(subcommand) and records the commands.
func recordedGit(reply func(subcommand string) string) *run.Recorder {
	return &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		return []byte(reply(command.Args[2])), nil
	}}
}

func TestCheckedOutBranchRefusesDetachedHead(t *testing.T) {
	recorder := recordedGit(func(string) string { return "\n" })
	if _, err := worktrees.CheckedOutBranch(t.Context(), "/repo/wt", recorder.Run); err == nil || err.Error() != "Worktree mode requires a branch; HEAD is detached at /repo/wt" {
		t.Fatalf("detached HEAD: %v", err)
	}
	want := []string{"-C", "/repo/wt", "branch", "--show-current"}
	if got := recorder.Calls[0].Args; !slices.Equal(got, want) {
		t.Fatalf("command %v, want %v", got, want)
	}
}

func TestWorktreeHeldWorkNamesBoth(t *testing.T) {
	recorder := recordedGit(func(subcommand string) string {
		switch subcommand {
		case "rev-list":
			return "2\n"
		case "status":
			return " M a.go\n"
		}
		return ""
	})
	got, err := worktrees.WorktreeHeldWork(t.Context(), "/repo/wt", "main", recorder.Run)
	if err != nil || got != "unmerged commits and uncommitted changes" {
		t.Fatalf("held work %q, %v", got, err)
	}
}

// TestRunWorktreeCommandTrims checks that a command's output comes back without the whitespace around it.
func TestRunWorktreeCommandTrims(t *testing.T) {
	var runner run.Runner = func(_ context.Context, _ run.Command) ([]byte, error) { return []byte(" main \n"), nil }
	got, err := worktrees.RunWorktreeCommand(t.Context(), runner)("git", []string{"branch"}, nil)
	if err != nil || got != "main" {
		t.Fatalf("output %q, %v", got, err)
	}
}
