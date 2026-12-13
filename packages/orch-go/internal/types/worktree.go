// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/worktree.ts.
package types

// WorktreeProviderId is every tool orch can make an agent's worktree with.
type WorktreeProviderId string

var WorktreeProviderIds = [...]WorktreeProviderId{WorktreeProviderIdGit, WorktreeProviderIdWorktrunk}

const (
	WorktreeProviderIdGit       WorktreeProviderId = "git"
	WorktreeProviderIdWorktrunk WorktreeProviderId = "worktrunk"
)

// Valid reports whether the worktree provider is declared.
func (v WorktreeProviderId) Valid() bool {
	return v == WorktreeProviderIdGit || v == WorktreeProviderIdWorktrunk
}

// IsWorktreeProviderId reports whether value is a declared worktree provider.
func IsWorktreeProviderId(value string) bool { return WorktreeProviderId(value).Valid() }

// WorktreeConfig is the worktrees section of settings.json, fully resolved.
type WorktreeConfig struct {
	Provider          WorktreeProviderId `json:"provider"`
	BranchPrefix      string             `json:"branch_prefix"`
	Directory         string             `json:"directory"`
	WorktrunkCommands []string           `json:"worktrunk_commands"`
	CopyIgnored       bool               `json:"copy_ignored"`
	TimeoutMs         int64              `json:"timeout_ms"`
}

// AgentWorktree is one worktree an agent runs in.
type AgentWorktree struct {
	Path     string             `json:"path"`
	Branch   string             `json:"branch"`
	Base     string             `json:"base"`
	Provider WorktreeProviderId `json:"provider"`
}

// WorktreeCreateRequest asks to make the worktree and branch.
type WorktreeCreateRequest struct {
	From   string `json:"from"`
	Root   string `json:"root"`
	Name   string `json:"name"`
	Branch string `json:"branch"`
	Base   string `json:"base"`
}

// WorktreeProvisionRequest asks to bring across what .worktreeinclude names and git left behind.
type WorktreeProvisionRequest struct {
	Source   string `json:"source"`
	Worktree string `json:"worktree"`
	Base     string `json:"base"`
}

// WorktreeLandRequest asks to put the branch's commits on the base.
type WorktreeLandRequest struct {
	Root     string `json:"root"`
	Worktree string `json:"worktree"`
	Branch   string `json:"branch"`
	Base     string `json:"base"`
}

// WorktreeRemoveRequest asks to remove a worktree.
type WorktreeRemoveRequest struct {
	Root     string `json:"root"`
	Worktree string `json:"worktree"`
	Branch   string `json:"branch"`
	Discard  bool   `json:"discard"`
}

// WorktreeLanding is every way a provider lands a branch on its base.
type WorktreeLanding string

var WorktreeLandings = [...]WorktreeLanding{WorktreeLandingFastForward, WorktreeLandingMergeCommit, WorktreeLandingRebase}

const (
	WorktreeLandingFastForward WorktreeLanding = "fast-forward"
	WorktreeLandingMergeCommit WorktreeLanding = "merge-commit"
	WorktreeLandingRebase      WorktreeLanding = "rebase"
)

// Valid reports whether the worktree landing is declared.
func (v WorktreeLanding) Valid() bool {
	return v == WorktreeLandingFastForward || v == WorktreeLandingMergeCommit || v == WorktreeLandingRebase
}

// WorktreeProvider is one tool's whole surface. A method that the TypeScript throws from returns its error last.
type WorktreeProvider interface {
	ID() WorktreeProviderId
	RepositoryDirectory() *string
	Unavailable() *string
	Create(request WorktreeCreateRequest) (string, error)
	Provision(request WorktreeProvisionRequest) error
	Land(request WorktreeLandRequest) (WorktreeLanding, error)
	Remove(request WorktreeRemoveRequest) error
}

// WorktreeExec runs one command and returns its stdout. It returns an error when the command fails.
type WorktreeExec func(file string, args []string, timeoutMs *int64) (string, error)
