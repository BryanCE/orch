package worktrees

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// includeFileName is the file that names the gitignored files a new worktree gets.
const includeFileName = ".worktreeinclude"

// includedIgnored returns what is both gitignored and included. git collapses each list to whole
// directories where it can, so one side may hold `pkg/` and the other `pkg/gen.ts`: the narrower wins.
func includedIgnored(included, ignored []string) []string {
	inside := func(entry, directory string) bool {
		return strings.HasSuffix(directory, "/") && strings.HasPrefix(entry, directory)
	}
	matched := []string{}
	for _, include := range included {
		insideIgnored := false
		for _, entry := range ignored {
			if inside(include, entry) {
				insideIgnored = true
				break
			}
		}
		if slices.Contains(ignored, include) || insideIgnored {
			matched = append(matched, include)
			continue
		}
		for _, entry := range ignored {
			if inside(entry, include) {
				matched = append(matched, entry)
			}
		}
	}
	seen := map[string]bool{}
	result := []string{}
	for _, entry := range matched {
		if !seen[entry] {
			seen[entry] = true
			result = append(result, entry)
		}
	}
	return result
}

// lines returns the non-empty lines of text, which a line ends with a line feed, with or without a carriage return.
func lines(text string) []string {
	result := []string{}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}

// validName returns an error unless name is one path element.
func validName(name string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `\/`) {
		return fmt.Errorf("Invalid worktree name: %s", name)
	}
	return nil
}

// gitProvider is plain `git worktree`, in a directory orch keeps under the repository root.
type gitProvider struct {
	config types.WorktreeConfig
	exec   types.WorktreeExec
}


// gitWorktrees returns plain `git worktree`, in a directory orch keeps under the repository root.
func gitWorktrees(config types.WorktreeConfig, exec types.WorktreeExec) *gitProvider {
	return &gitProvider{config: config, exec: exec}
}

// git runs git in directory with args, with the configured timeout.
func (p *gitProvider) git(directory string, args ...string) (string, error) {
	timeout := p.config.TimeoutMs
	return p.exec("git", concatArgs([]string{"-C", directory}, args...), &timeout)
}

// ID is the provider's identity.
// handle lends the provider's operations as a types.WorktreeProvider.
func (p *gitProvider) handle() types.WorktreeProvider {
	return types.WorktreeProvider{ID: p.ID, RepositoryDirectory: p.RepositoryDirectory, Unavailable: p.Unavailable, Create: p.Create, Provision: p.Provision, Land: p.Land, Remove: p.Remove}
}

func (p *gitProvider) ID() types.WorktreeProviderId { return orchd.Git }

// RepositoryDirectory is the directory under the repository root this provider fills.
func (p *gitProvider) RepositoryDirectory() *string {
	directory := p.config.Directory
	return &directory
}

// Unavailable is nil: git is on every machine orch runs on.
func (p *gitProvider) Unavailable() *string { return nil }

// Create makes the worktree and its branch, and returns the worktree's path.
func (p *gitProvider) Create(request types.WorktreeCreateRequest) (string, error) {
	if err := validName(request.Name); err != nil {
		return "", err
	}
	path := filepath.Join(request.Root, p.config.Directory, request.Name)
	if _, err := p.git(request.Root, "worktree", "add", "-b", request.Branch, path, request.Base); err != nil {
		return "", err
	}
	return path, nil
}

// Provision brings across what .worktreeinclude names and git left behind. No such file, no copy.
func (p *gitProvider) Provision(request types.WorktreeProvisionRequest) error {
	includeFile := filepath.Join(request.Source, includeFileName)
	if _, err := os.Stat(includeFile); err != nil {
		return nil
	}
	untracked := []string{"ls-files", "--others", "--ignored", "--directory", "--no-empty-directory"}
	includedOut, err := p.git(request.Source, concatArgs(untracked, "--exclude-from="+includeFile)...)
	if err != nil {
		return err
	}
	ignoredOut, err := p.git(request.Source, concatArgs(untracked, "--exclude-standard")...)
	if err != nil {
		return err
	}
	for _, entry := range includedIgnored(lines(includedOut), lines(ignoredOut)) {
		if strings.HasPrefix(entry, p.config.Directory+"/") {
			continue
		}
		destination := filepath.Join(request.Worktree, entry)
		if err := os.MkdirAll(filepath.Dir(destination), os.ModePerm); err != nil {
			return err
		}
		if err := util.CopyTree(filepath.Join(request.Source, entry), destination); err != nil {
			return err
		}
	}
	return nil
}

// mergeIn merges inside the checkout that holds the base, so that checkout stays current.
func (p *gitProvider) mergeIn(checkout string, request types.WorktreeLandRequest) (types.WorktreeLanding, error) {
	return landWithAbort(
		func() (types.WorktreeLanding, error) {
			if _, err := p.git(checkout, "merge", "--ff-only", request.Branch); err == nil {
				return types.WorktreeLandingFastForward, nil
			}
			if _, err := p.git(checkout, "merge", "--no-ff", "--no-edit", request.Branch); err != nil {
				return "", err
			}
			return types.WorktreeLandingMergeCommit, nil
		},
		func() error {
			output, err := p.git(checkout, "merge", "--abort")
			if err != nil && output != "" {
				return fmt.Errorf("%w: %s", err, output)
			}
			return err
		},
		func(err error) string {
			return fmt.Sprintf("Merge conflict approving %s; merge aborted and both branches were left untouched. Resolve conflicts and retry, or reject with feedback. Details: %s", request.Branch, trimmedMessage(err))
		},
	)
}

// fastForward moves a base that no checkout holds forward, which touches no files.
func (p *gitProvider) fastForward(request types.WorktreeLandRequest) (types.WorktreeLanding, error) {
	if _, err := p.git(request.Root, "fetch", ".", request.Branch+":"+request.Base); err != nil {
		return "", fmt.Errorf("%s is checked out nowhere and %s does not fast-forward it. Check %s out and retry. Details: %s", request.Base, request.Branch, request.Base, trimmedMessage(err))
	}
	return types.WorktreeLandingFastForward, nil
}

// Land puts the branch's commits on the base. Refusing leaves both branches as they were.
func (p *gitProvider) Land(request types.WorktreeLandRequest) (types.WorktreeLanding, error) {
	linked, err := linkedWorktrees(request.Root, p.exec)
	if err != nil {
		return "", err
	}
	for _, checkout := range linked {
		if checkout.Branch.Set && checkout.Branch.Value == request.Base {
			return p.mergeIn(checkout.Path, request)
		}
	}
	return p.fastForward(request)
}

// Remove removes the worktree and deletes its branch. A discard also throws away uncommitted changes and unmerged commits.
func (p *gitProvider) Remove(request types.WorktreeRemoveRequest) error {
	args := []string{"worktree", "remove"}
	if request.Discard {
		args = append(args, "--force")
	}
	if _, err := p.git(request.Root, append(args, request.Worktree)...); err != nil {
		return err
	}
	flag := "-d"
	if request.Discard {
		flag = "-D"
	}
	_, err := p.git(request.Root, "branch", flag, request.Branch)
	return err
}
