// Package worktrees is the worktree providers, the agent's worktrees and what a git repository says about itself.
package worktrees

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// gitdirLine is the gitdir line of a .git file, whose value runs to the end of the line.
var gitdirLine = regexp.MustCompile(`(?m)^gitdir:[` + js.SpaceClass + `]*(.+)$`)

// blockSeparator and lineBreak split `git worktree list --porcelain` into its blocks and their lines.
var (
	blockSeparator = regexp.MustCompile("\r?\n\r?\n")
	lineBreak      = regexp.MustCompile(`\r?\n`)
)

// branchRef is the prefix of the branch line in a porcelain worktree block.
const branchRef = "branch refs/heads/"

// trimmedMessage returns an error's message without the whitespace around it.
func trimmedMessage(err error) string {
	return js.Trim(err.Error())
}

// concatArgs returns a new argument list: base followed by extra, without changing base.
func concatArgs(base []string, extra ...string) []string {
	return append(append([]string{}, base...), extra...)
}

// RunWorktreeCommand returns the worktree command runner over a process runner: it runs file with args,
// within timeoutMs when that is set, and returns its standard output with the whitespace around it removed.
func RunWorktreeCommand(ctx context.Context, runner run.Runner) types.WorktreeExec {
	return func(file string, args []string, timeoutMs *int64) (string, error) {
		commandCtx := ctx
		if timeoutMs != nil {
			var cancel context.CancelFunc
			commandCtx, cancel = context.WithTimeout(ctx, time.Duration(*timeoutMs)*time.Millisecond)
			defer cancel()
		}
		out, err := runner(commandCtx, run.Command{Name: file, Args: args})
		if err != nil {
			return "", err
		}
		return js.Trim(string(out)), nil
	}
}

// git runs git in directory with args through runner, and returns its output.
func git(ctx context.Context, runner run.Runner, directory string, args ...string) (string, error) {
	return RunWorktreeCommand(ctx, runner)("git", concatArgs([]string{"-C", directory}, args...), nil)
}

// linkedRoot returns the main repository behind one .git file. A submodule's has no commondir and
// stands for itself, which is what its directory is.
func linkedRoot(directory, marker string) (string, error) {
	data, err := os.ReadFile(marker)
	if err != nil {
		return "", err
	}
	match := gitdirLine.FindStringSubmatch(string(data))
	if match == nil {
		return directory, nil
	}
	privateDir := js.ResolvePath(directory, js.Trim(match[1]))
	commondir := filepath.Join(privateDir, "commondir")
	if _, err := os.Stat(commondir); err != nil {
		return directory, nil
	}
	content, err := os.ReadFile(commondir)
	if err != nil {
		return "", err
	}
	return filepath.Dir(js.ResolvePath(privateDir, js.Trim(string(content)))), nil
}

// RepositoryRootOf returns the main root of the repository directory sits in, or nil outside one. Every
// linked worktree answers with the same root. It walks up the directories rather than asking git, because
// it runs on every peer resolution, and a subprocess per check is not affordable there.
func RepositoryRootOf(directory string) (orchd.Optional[string], error) {
	current, err := filepath.Abs(directory)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	for {
		marker := filepath.Join(current, ".git")
		if info, statErr := os.Stat(marker); statErr == nil {
			root := current
			if info.Mode().IsRegular() {
				root, err = linkedRoot(current, marker)
				if err != nil {
					return orchd.Optional[string]{}, err
				}
			}
			return orchd.Some(root), nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return orchd.Optional[string]{}, nil
		}
		current = parent
	}
}

// RepositoryCommonRoot returns the main repository root shared by every linked worktree. It throws outside one.
func RepositoryCommonRoot(directory string) (string, error) {
	var root orchd.Optional[string]
	if _, err := os.Stat(directory); err == nil {
		found, rootErr := RepositoryRootOf(directory)
		if rootErr != nil {
			return "", rootErr
		}
		root = found
	}
	if !root.Set {
		return "", fmt.Errorf("Worktree mode requires a git repository: %s", directory)
	}
	return root.Value, nil
}

// CheckedOutBranch returns the branch checked out at directory. It throws on a detached HEAD: nothing can land there.
func CheckedOutBranch(ctx context.Context, directory string, runner run.Runner) (string, error) {
	branch, err := git(ctx, runner, directory, "branch", "--show-current")
	if err != nil {
		return "", err
	}
	if branch == "" {
		return "", fmt.Errorf("Worktree mode requires a branch; HEAD is detached at %s", directory)
	}
	return branch, nil
}

// branchExists reports whether a branch exists in the repository at root.
func branchExists(ctx context.Context, root, branch string, runner run.Runner) (bool, error) {
	out, err := git(ctx, runner, root, "branch", "--list", branch)
	return out != "", err
}

// checkoutRoot returns the top of the checkout directory sits in, which a linked worktree has its own of.
func checkoutRoot(ctx context.Context, directory string, runner run.Runner) (string, error) {
	root, err := git(ctx, runner, directory, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(root)
}

// checkoutSubdirectory returns where directory sits inside its own checkout, so an agent launched from a
// package starts in that package of its worktree.
func checkoutSubdirectory(ctx context.Context, directory string, runner run.Runner) (string, error) {
	root, err := checkoutRoot(ctx, directory, runner)
	if err != nil {
		return "", err
	}
	actual, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return "", err
	}
	inside, err := filepath.Rel(root, actual)
	if err != nil {
		return "", err
	}
	if inside == "." {
		inside = ""
	}
	if strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return "", nil
	}
	return inside, nil
}

// linkedWorktree is one checkout of a repository. Branch is nil on a detached HEAD.
type linkedWorktree struct {
	Path   string                 `json:"path"`
	Branch orchd.Optional[string] `json:"branch"`
}

// afterPrefix returns the rest of the first line that starts with prefix, and whether one does.
func afterPrefix(lines []string, prefix string) (string, bool) {
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			return line[len(prefix):], true
		}
	}
	return "", false
}

// linkedWorktrees returns every checkout of a repository, as `git worktree list --porcelain` states them.
func linkedWorktrees(root string, exec types.WorktreeExec) ([]linkedWorktree, error) {
	output, err := exec("git", []string{"-C", root, "worktree", "list", "--porcelain"}, nil)
	if err != nil {
		return nil, err
	}
	result := []linkedWorktree{}
	for _, block := range blockSeparator.Split(output, -1) {
		lines := lineBreak.Split(block, -1)
		path, ok := afterPrefix(lines, "worktree ")
		if !ok {
			continue
		}
		entry := linkedWorktree{Path: path}
		if branch, found := afterPrefix(lines, branchRef); found {
			entry.Branch = orchd.Some(branch)
		}
		result = append(result, entry)
	}
	return result, nil
}

// numberOf reads a count that git printed, which is always a whole number.
func numberOf(out string) (int64, error) {
	return strconv.ParseInt(out, 10, 64)
}

// worktreeHasCommitsAheadOf reports whether a worktree has commits its base does not.
func worktreeHasCommitsAheadOf(ctx context.Context, worktree, base string, runner run.Runner) (bool, error) {
	out, err := git(ctx, runner, worktree, "rev-list", "--count", base+"..HEAD")
	if err != nil {
		return false, err
	}
	count, err := numberOf(out)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// WorktreeHasChanges reports whether a worktree has uncommitted changes.
func WorktreeHasChanges(ctx context.Context, worktree string, runner run.Runner) (bool, error) {
	out, err := git(ctx, runner, worktree, "status", "--porcelain")
	return out != "", err
}

// WorktreeHeldWork returns what a worktree holds that removing it would lose, as words ("unmerged commits
// and uncommitted changes"), or "" when it holds nothing.
func WorktreeHeldWork(ctx context.Context, worktree, base string, runner run.Runner) (string, error) {
	ahead, err := worktreeHasCommitsAheadOf(ctx, worktree, base, runner)
	if err != nil {
		return "", err
	}
	changed, err := WorktreeHasChanges(ctx, worktree, runner)
	if err != nil {
		return "", err
	}
	var words []string
	if ahead {
		words = append(words, "unmerged commits")
	}
	if changed {
		words = append(words, "uncommitted changes")
	}
	return strings.Join(words, " and "), nil
}

// WorktreeReviewSummary returns a compact summary and diff for a branch under review.
func WorktreeReviewSummary(ctx context.Context, worktree, base, branch string, runner run.Runner) (orchd.WorktreeReview, error) {
	out, err := git(ctx, runner, worktree, "rev-list", "--count", base+".."+branch)
	if err != nil {
		return orchd.WorktreeReview{}, err
	}
	commitsAhead, err := numberOf(out)
	if err != nil {
		return orchd.WorktreeReview{}, err
	}
	review := orchd.WorktreeReview{CommitsAhead: commitsAhead}
	if commitsAhead > 0 {
		review.Summary, err = git(ctx, runner, worktree, "log", "-1", "--format=%s", branch)
		if err != nil {
			return orchd.WorktreeReview{}, err
		}
		review.Diff, err = git(ctx, runner, worktree, "diff", base+"..."+branch)
		if err != nil {
			return orchd.WorktreeReview{}, err
		}
	}
	return review, nil
}
