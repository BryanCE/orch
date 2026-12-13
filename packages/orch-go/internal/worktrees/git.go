package worktrees

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// includeFileName is the file that names the gitignored files a new worktree gets.
const includeFileName = ".worktreeinclude"

// IncludedIgnored returns what is both gitignored and included. git collapses each list to whole
// directories where it can, so one side may hold `pkg/` and the other `pkg/gen.ts`: the narrower wins.
func IncludedIgnored(included, ignored []string) []string {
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

// exists reports whether something is at path, a symlink included.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// CopyFile copies source to a new file at destination with the same permission bits.
func CopyFile(source, destination string, mode fs.FileMode) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// copyPath copies source to destination the way Node's cpSync does with recursive and verbatimSymlinks and
// without force: a symlink is copied as the same link, and what already exists at destination is left as it is.
func copyPath(source, destination string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		if exists(destination) {
			return nil
		}
		target, err := os.Readlink(source)
		if err != nil {
			return err
		}
		return os.Symlink(target, destination)
	}
	if info.IsDir() {
		if err := os.Mkdir(destination, info.Mode().Perm()); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyPath(filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if exists(destination) {
		return nil
	}
	return CopyFile(source, destination, info.Mode().Perm())
}

// gitProvider is plain `git worktree`, in a directory orch keeps under the repository root.
type gitProvider struct {
	config types.WorktreeConfig
	exec   types.WorktreeExec
}

var _ types.WorktreeProvider = (*gitProvider)(nil)

// GitWorktrees returns plain `git worktree`, in a directory orch keeps under the repository root.
func GitWorktrees(config types.WorktreeConfig, exec types.WorktreeExec) types.WorktreeProvider {
	return &gitProvider{config: config, exec: exec}
}

// git runs git in directory with args, with the configured timeout.
func (p *gitProvider) git(directory string, args ...string) (string, error) {
	timeout := p.config.TimeoutMs
	return p.exec("git", concatArgs([]string{"-C", directory}, args...), &timeout)
}

// ID is the provider's identity.
func (p *gitProvider) ID() types.WorktreeProviderId { return types.WorktreeProviderIdGit }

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
	for _, entry := range IncludedIgnored(lines(includedOut), lines(ignoredOut)) {
		if strings.HasPrefix(entry, p.config.Directory+"/") {
			continue
		}
		destination := filepath.Join(request.Worktree, entry)
		if err := os.MkdirAll(filepath.Dir(destination), os.ModePerm); err != nil {
			return err
		}
		if err := copyPath(filepath.Join(request.Source, entry), destination); err != nil {
			return err
		}
	}
	return nil
}

// mergeIn merges inside the checkout that holds the base, so that checkout stays current.
func (p *gitProvider) mergeIn(checkout string, request types.WorktreeLandRequest) (types.WorktreeLanding, error) {
	if _, err := p.git(checkout, "merge", "--ff-only", request.Branch); err == nil {
		return types.WorktreeLandingFastForward, nil
	}
	if _, err := p.git(checkout, "merge", "--no-ff", "--no-edit", request.Branch); err != nil {
		_, _ = p.git(checkout, "merge", "--abort")
		return "", fmt.Errorf("Merge conflict approving %s; merge aborted and both branches were left untouched. Resolve conflicts and retry, or reject with feedback. Details: %s", request.Branch, trimmedMessage(err))
	}
	return types.WorktreeLandingMergeCommit, nil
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
	linked, err := LinkedWorktrees(request.Root, p.exec)
	if err != nil {
		return "", err
	}
	for _, checkout := range linked {
		if checkout.Branch != nil && *checkout.Branch == request.Base {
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
