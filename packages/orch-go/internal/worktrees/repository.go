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

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// gitdirLine is the gitdir line of a .git file, whose value runs to the end of the line.
var gitdirLine = regexp.MustCompile(`(?m)^gitdir:\s*(.+)$`)

// blockSeparator and lineBreak split `git worktree list --porcelain` into its blocks and their lines.
var (
	blockSeparator = regexp.MustCompile("\r?\n\r?\n")
	lineBreak      = regexp.MustCompile(`\r?\n`)
)

// branchRef is the prefix of the branch line in a porcelain worktree block.
const branchRef = "branch refs/heads/"

// isJSSpace reports whether r is whitespace to JavaScript: what its trim and \s match.
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u00a0', '\u1680', '\u2028', '\u2029', '\u202f', '\u205f', '\u3000', '\ufeff':
		return true
	}
	return r >= '\u2000' && r <= '\u200a'
}

// trimmedMessage returns an error's message without the whitespace around it.
func trimmedMessage(err error) string {
	return strings.TrimFunc(err.Error(), isJSSpace)
}

// concatArgs returns a new argument list: base followed by extra, without changing base.
func concatArgs(base []string, extra ...string) []string {
	return append(append([]string{}, base...), extra...)
}

// RunWorktreeCommand returns the worktree command runner over a process runner: it runs file with args,
// within timeoutMs when that is set, and returns its standard output with the whitespace around it removed.
func RunWorktreeCommand(runner run.Runner) types.WorktreeExec {
	return func(file string, args []string, timeoutMs *int64) (string, error) {
		ctx := context.Background()
		if timeoutMs != nil {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, time.Duration(*timeoutMs)*time.Millisecond)
			defer cancel()
		}
		out, err := runner(ctx, run.Command{Name: file, Args: args})
		if err != nil {
			return "", err
		}
		return strings.TrimFunc(string(out), isJSSpace), nil
	}
}

// git runs git in directory with args through runner, and returns its output.
func git(runner run.Runner, directory string, args ...string) (string, error) {
	return RunWorktreeCommand(runner)("git", concatArgs([]string{"-C", directory}, args...), nil)
}

// resolvePath returns target as an absolute path: target itself when it is absolute, else target under base.
func resolvePath(base, target string) string {
	if filepath.IsAbs(target) {
		return filepath.Clean(target)
	}
	return filepath.Join(base, target)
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
	privateDir := resolvePath(directory, strings.TrimFunc(match[1], isJSSpace))
	commondir := filepath.Join(privateDir, "commondir")
	if _, err := os.Stat(commondir); err != nil {
		return directory, nil
	}
	content, err := os.ReadFile(commondir)
	if err != nil {
		return "", err
	}
	return filepath.Dir(resolvePath(privateDir, strings.TrimFunc(string(content), isJSSpace))), nil
}

// RepositoryRootOf returns the main root of the repository directory sits in, or nil outside one. Every
// linked worktree answers with the same root. It walks up the directories rather than asking git, because
// it runs on every peer resolution, and a subprocess per check is not affordable there.
func RepositoryRootOf(directory string) (*string, error) {
	current, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}
	for {
		marker := filepath.Join(current, ".git")
		if info, statErr := os.Stat(marker); statErr == nil {
			root := current
			if info.Mode().IsRegular() {
				root, err = linkedRoot(current, marker)
				if err != nil {
					return nil, err
				}
			}
			return &root, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return nil, nil
		}
		current = parent
	}
}

// RepositoryCommonRoot returns the main repository root shared by every linked worktree. It throws outside one.
func RepositoryCommonRoot(directory string) (string, error) {
	var root *string
	if _, err := os.Stat(directory); err == nil {
		found, rootErr := RepositoryRootOf(directory)
		if rootErr != nil {
			return "", rootErr
		}
		root = found
	}
	if root == nil {
		return "", fmt.Errorf("Worktree mode requires a git repository: %s", directory)
	}
	return *root, nil
}

// CheckedOutBranch returns the branch checked out at directory. It throws on a detached HEAD: nothing can land there.
func CheckedOutBranch(directory string, runner run.Runner) (string, error) {
	branch, err := git(runner, directory, "branch", "--show-current")
	if err != nil {
		return "", err
	}
	if branch == "" {
		return "", fmt.Errorf("Worktree mode requires a branch; HEAD is detached at %s", directory)
	}
	return branch, nil
}

// BranchExists reports whether a branch exists in the repository at root.
func BranchExists(root, branch string, runner run.Runner) (bool, error) {
	out, err := git(runner, root, "branch", "--list", branch)
	return out != "", err
}

// CheckoutRoot returns the top of the checkout directory sits in, which a linked worktree has its own of.
func CheckoutRoot(directory string, runner run.Runner) (string, error) {
	root, err := git(runner, directory, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(root)
}

// CheckoutSubdirectory returns where directory sits inside its own checkout, so an agent launched from a
// package starts in that package of its worktree.
func CheckoutSubdirectory(directory string, runner run.Runner) (string, error) {
	root, err := CheckoutRoot(directory, runner)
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

// LinkedWorktree is one checkout of a repository. Branch is nil on a detached HEAD.
type LinkedWorktree struct {
	Path   string  `json:"path"`
	Branch *string `json:"branch"`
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

// LinkedWorktrees returns every checkout of a repository, as `git worktree list --porcelain` states them.
func LinkedWorktrees(root string, exec types.WorktreeExec) ([]LinkedWorktree, error) {
	output, err := exec("git", []string{"-C", root, "worktree", "list", "--porcelain"}, nil)
	if err != nil {
		return nil, err
	}
	result := []LinkedWorktree{}
	for _, block := range blockSeparator.Split(output, -1) {
		lines := lineBreak.Split(block, -1)
		path, ok := afterPrefix(lines, "worktree ")
		if !ok {
			continue
		}
		entry := LinkedWorktree{Path: path}
		if branch, found := afterPrefix(lines, branchRef); found {
			entry.Branch = &branch
		}
		result = append(result, entry)
	}
	return result, nil
}

// numberOf reads a count that git printed, which is always a whole number.
func numberOf(out string) (int, error) {
	return strconv.Atoi(out)
}

// WorktreeHasCommitsAheadOf reports whether a worktree has commits its base does not.
func WorktreeHasCommitsAheadOf(worktree, base string, runner run.Runner) (bool, error) {
	out, err := git(runner, worktree, "rev-list", "--count", base+"..HEAD")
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
func WorktreeHasChanges(worktree string, runner run.Runner) (bool, error) {
	out, err := git(runner, worktree, "status", "--porcelain")
	return out != "", err
}

// WorktreeHeldWork returns what a worktree holds that removing it would lose, as words ("unmerged commits
// and uncommitted changes"), or "" when it holds nothing.
func WorktreeHeldWork(worktree, base string, runner run.Runner) (string, error) {
	ahead, err := WorktreeHasCommitsAheadOf(worktree, base, runner)
	if err != nil {
		return "", err
	}
	changed, err := WorktreeHasChanges(worktree, runner)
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

// WorktreeReview is a compact summary and diff for a branch under review.
type WorktreeReview struct {
	Summary      string `json:"summary"`
	Diff         string `json:"diff"`
	CommitsAhead int    `json:"commitsAhead"`
}

// WorktreeReviewSummary returns a compact summary and diff for a branch under review.
func WorktreeReviewSummary(worktree, base, branch string, runner run.Runner) (WorktreeReview, error) {
	out, err := git(runner, worktree, "rev-list", "--count", base+".."+branch)
	if err != nil {
		return WorktreeReview{}, err
	}
	commitsAhead, err := numberOf(out)
	if err != nil {
		return WorktreeReview{}, err
	}
	review := WorktreeReview{CommitsAhead: commitsAhead}
	if commitsAhead > 0 {
		review.Summary, err = git(runner, worktree, "log", "-1", "--format=%s", branch)
		if err != nil {
			return WorktreeReview{}, err
		}
		review.Diff, err = git(runner, worktree, "diff", base+"..."+branch)
		if err != nil {
			return WorktreeReview{}, err
		}
	}
	return review, nil
}
