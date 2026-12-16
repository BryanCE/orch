// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file: this one is packages/orch/src/types/worktree.ts.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// WorktreeProviderId is every tool orch can make an agent's worktree with.
type WorktreeProviderId = orchd.WorktreeProvider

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
type AgentWorktree = orchd.AgentWorktree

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
type WorktreeLanding = orchd.WorktreeLanding

const (
	WorktreeLandingFastForward = orchd.FastForward
	WorktreeLandingMergeCommit = orchd.MergeCommit
	WorktreeLandingRebase      = orchd.Rebase
)

// WorktreeProvider is one tool's whole surface: each field is one of its operations. An operation that the TypeScript
// throws from returns its error last.
type WorktreeProvider struct {
	ID                  func() WorktreeProviderId
	RepositoryDirectory func() *string
	Unavailable         func() *string
	Create              func(request WorktreeCreateRequest) (string, error)
	Provision           func(request WorktreeProvisionRequest) error
	Land                func(request WorktreeLandRequest) (WorktreeLanding, error)
	Remove              func(request WorktreeRemoveRequest) error
}

// worktreeOperations is the whole surface of one worktree tool.
type worktreeOperations interface {
	ID() WorktreeProviderId
	RepositoryDirectory() *string
	Unavailable() *string
	Create(request WorktreeCreateRequest) (string, error)
	Provision(request WorktreeProvisionRequest) error
	Land(request WorktreeLandRequest) (WorktreeLanding, error)
	Remove(request WorktreeRemoveRequest) error
}

// LendWorktreeProvider lends a worktree tool's operations as a WorktreeProvider.
func LendWorktreeProvider(provider worktreeOperations) WorktreeProvider {
	return WorktreeProvider{ID: provider.ID, RepositoryDirectory: provider.RepositoryDirectory, Unavailable: provider.Unavailable, Create: provider.Create, Provision: provider.Provision, Land: provider.Land, Remove: provider.Remove}
}

// WorktreeExec runs one command and returns its stdout. It returns an error when the command fails.
type WorktreeExec func(file string, args []string, timeoutMs *int64) (string, error)
