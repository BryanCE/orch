package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// WorktreeIntent is a worktree a launch asked for: the provider that makes it, and orchd's
// worktree settings.
type WorktreeIntent struct {
	Provider WorktreeProviderId
	Config   WorktreeConfig
}

// SpawnAgentPlan is one agent a spawn launches. Its Form is nil for an agent on a linked host:
// that host's orchd resolves its form.
type SpawnAgentPlan struct {
	// RequestedForm is the form the spawn asked for with `--form`, unresolved; a linked host
	// resolves it.
	RequestedForm orchd.Optional[orchd.FormId]
	Backend       Backend[BackendHandle]
	Name          string
	Adapter       AdapterId
	Model         string
	Thinking      ThinkingLevel
	// Prompt is the initial task, or nil when the fleet starts idle. All agents have one or none
	// have one.
	Prompt orchd.Optional[string]
	// ReadOnly is set for a read-only agent, with the one directory it may write in. Its launch
	// builds the policy.
	ReadOnly *ReadOnly
	Form     orchd.Optional[orchd.FormId]
}

// SpawnHost is the linked host a spawn's agents run on.
type SpawnHost struct {
	Name string
}

// SpawnSettings is what one spawn launches.
type SpawnSettings struct {
	Backend string
	// Tab is the tab --tab named: an existing match is joined, not recreated. Nil rolls a free
	// label.
	Tab orchd.Optional[string]
	// BackendChosen is true when the human chose the plexer: `--plexer` or the default in
	// `settings.json`. A chosen plexer is one orch may open a home in. A plexer orch only probed
	// is not.
	BackendChosen bool
	Cwd           string
	Space         orchd.Optional[string]
	// Host is the linked host the agents run on, headless; nil runs them here.
	Host   *SpawnHost
	Prefix string
	// Agents holds one resolved plan per agent.
	Agents []SpawnAgentPlan
	// Worktree is nil when these agents run in the directory they were launched from.
	Worktree *WorktreeIntent
	// Worker is true when the agents launch as workers: they may not spawn.
	Worker bool
	// Lane is the queue lane every agent drains; nil for no lane.
	Lane   orchd.Optional[Lane]
	Fleet  OrchSettingsFleet
	Tiling OrchSettingsTiling
}
