package worktrees

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// windowsTerminal matches a path inside WindowsApps. On Windows `wt` is Windows Terminal, and running it opens a window.
var windowsTerminal = regexp.MustCompile(`(?i)[\\/]WindowsApps[\\/]`)

// commandWords returns one configured entry as argv. A whole entry that is a file is a path, spaces and all.
func commandWords(entry string) []string {
	if _, err := os.Stat(entry); err == nil {
		return []string{entry}
	}
	words := js.Fields(entry)
	if len(words) == 0 {
		return []string{""}
	}
	return words
}

// runnable reports whether argv names a program that runs here: an absolute path that exists, or a name on
// PATH that is not Windows Terminal.
func runnable(getenv func(string) string, argv []string) bool {
	if len(argv) == 0 {
		return false
	}
	binary := argv[0]
	if js.IsAbsolute(binary) {
		_, err := os.Stat(binary)
		return err == nil
	}
	found, exists := util.BinaryPath(getenv, binary, runtime.GOOS)
	return exists && !windowsTerminal.MatchString(found)
}

// installedCommand is how to run worktrunk: its own override, else the first configured entry that resolves.
// It is looked up rather than typed into a shell, because an alias or a shell function exists only in the
// shell that defined it. found is false when nothing resolves, and the user must say what to run.
func installedCommand(getenv func(string) string, config types.WorktreeConfig) ([]string, bool) {
	if override := getenv("WORKTRUNK_BIN"); override != "" {
		return []string{override}, true
	}
	for _, entry := range config.WorktrunkCommands {
		argv := commandWords(entry)
		if runnable(getenv, argv) {
			return argv, true
		}
	}
	return nil, false
}

// missingReason says what is missing, and what to run to name worktrunk.
func missingReason(config types.WorktreeConfig) string {
	return "could not find worktrunk: tried " + strings.Join(config.WorktrunkCommands, ", ") + `. A shell alias is invisible to orch; say what to run with: orch settings worktrees.worktrunk_commands '["<command>"]'`
}

// switchReplyPath reads the path that worktrunk's switch reply names. The path must be non-empty.
func switchReplyPath(output string) (string, error) {
	var reply struct {
		Path orchd.Optional[string] `json:"path"`
	}
	if err := json.Unmarshal([]byte(output), &reply); err != nil {
		return "", err
	}
	if !reply.Path.Set || reply.Path.Value == "" {
		return "", errors.New("worktrunk switch reply names no path")
	}
	return reply.Path.Value, nil
}

// mergeReplyRebased reads whether worktrunk's merge reply says the branch was rebased first.
func mergeReplyRebased(output string) (bool, error) {
	var reply struct {
		Rebased orchd.Optional[bool] `json:"rebased"`
	}
	if err := json.Unmarshal([]byte(output), &reply); err != nil {
		return false, err
	}
	if !reply.Rebased.Set {
		return false, errors.New("worktrunk merge reply names no rebased flag")
	}
	return reply.Rebased.Value, nil
}

// worktrunk is worktrunk: its own worktree paths, and its project hooks on create, merge and remove.
type worktrunk struct {
	getenv func(string) string
	config types.WorktreeConfig
	exec   types.WorktreeExec
}


// worktrunkWorktrees returns worktrunk. Its `worktree-path` template picks the location and its project hooks
// run on create, merge and remove, which is the reason to choose it.
//
// `--yes` because no human answers a prompt here: a spawn has no stdin to ask on. Merges keep the agent's
// commits: without an LLM configured for it, worktrunk squashes them under a message that says nothing.
func worktrunkWorktrees(getenv func(string) string, config types.WorktreeConfig, exec types.WorktreeExec) *worktrunk {
	return &worktrunk{getenv: getenv, config: config, exec: exec}
}

// worktrunk runs worktrunk in directory with args, with the arguments that answer no prompt and print JSON.
func (p *worktrunk) worktrunk(directory string, args ...string) (string, error) {
	command, found := installedCommand(p.getenv, p.config)
	if !found || len(command) == 0 {
		return "", errors.New(missingReason(p.config))
	}
	argv := concatArgs(command[1:], "-C", directory)
	argv = append(argv, args...)
	argv = append(argv, "--yes", "--format", "json")
	timeout := p.config.TimeoutMs
	return p.exec(command[0], argv, &timeout)
}

// ID is the provider's identity.
// handle lends the provider's operations as a types.WorktreeProvider.
func (p *worktrunk) handle() types.WorktreeProvider {
	return types.WorktreeProvider{ID: p.ID, RepositoryDirectory: p.RepositoryDirectory, Unavailable: p.Unavailable, Create: p.Create, Provision: p.Provision, Land: p.Land, Remove: p.Remove}
}

func (p *worktrunk) ID() types.WorktreeProviderId { return orchd.Worktrunk }

// RepositoryDirectory is nil: worktrunk picks the directory itself.
func (p *worktrunk) RepositoryDirectory() *string { return nil }

// Unavailable says why worktrunk cannot run on this machine, or is nil when it can.
func (p *worktrunk) Unavailable() *string {
	if _, found := installedCommand(p.getenv, p.config); found {
		return nil
	}
	reason := missingReason(p.config)
	return &reason
}

// Create makes the worktree and its branch, and returns the worktree's path.
func (p *worktrunk) Create(request types.WorktreeCreateRequest) (string, error) {
	out, err := p.worktrunk(request.From, "switch", "--create", request.Branch, "--base", request.Base, "--no-cd")
	if err != nil {
		return "", err
	}
	return switchReplyPath(out)
}

// Provision brings across what .worktreeinclude names. `--require-include` keeps a repository with no
// .worktreeinclude from copying every gitignored file it has; worktrunk answers that case with an empty copy.
func (p *worktrunk) Provision(request types.WorktreeProvisionRequest) error {
	_, err := p.worktrunk(request.Worktree, "step", "copy-ignored", "--from", request.Base, "--require-include")
	return err
}

// merge lands the worktree's branch on its base through worktrunk, and reports whether worktrunk rebased it first.
func (p *worktrunk) merge(request types.WorktreeLandRequest) (bool, error) {
	out, err := p.worktrunk(request.Worktree, "merge", request.Base, "--no-squash", "--no-remove")
	if err != nil {
		return false, err
	}
	return mergeReplyRebased(out)
}

// Land puts the branch's commits on the base. Refusing leaves both branches as they were.
func (p *worktrunk) Land(request types.WorktreeLandRequest) (types.WorktreeLanding, error) {
	return landWithAbort(
		func() (types.WorktreeLanding, error) {
			rebased, err := p.merge(request)
			if err != nil {
				return "", err
			}
			if rebased {
				return types.WorktreeLandingRebase, nil
			}
			return types.WorktreeLandingFastForward, nil
		},
		func() error {
			// worktrunk stops mid-rebase on a conflict and leaves that in the worktree.
			timeout := p.config.TimeoutMs
			output, err := p.exec("git", []string{"-C", request.Worktree, "rebase", "--abort"}, &timeout)
			if err != nil && output != "" {
				return fmt.Errorf("%w: %s", err, output)
			}
			return err
		},
		func(err error) string {
			return fmt.Sprintf("Could not land %s on %s; both branches were left untouched. Resolve conflicts and retry, or reject with feedback. Details: %s", request.Branch, request.Base, trimmedMessage(err))
		},
	)
}

// Remove removes the worktree and its branch, in the foreground. A discard also forces both.
func (p *worktrunk) Remove(request types.WorktreeRemoveRequest) error {
	args := []string{"remove", request.Branch, "--foreground"}
	if request.Discard {
		args = append(args, "--force", "--force-delete")
	}
	_, err := p.worktrunk(request.Root, args...)
	return err
}
