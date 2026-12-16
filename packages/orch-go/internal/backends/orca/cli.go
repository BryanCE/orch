package orca

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// worktreeID is an Orca worktree id.
type worktreeID string

// tabID is an Orca tab id.
type tabID string

// leafID is an Orca layout leaf id.
type leafID string

// orcaTerminal is one terminal row from terminal list.
type orcaTerminal struct {
	Handle       string                  `json:"handle"`
	PtyID        orchd.Optional[string]  `json:"ptyId"`
	WorktreeID   worktreeID              `json:"worktreeId"`
	WorktreePath string                  `json:"worktreePath"`
	Branch       string                  `json:"branch"`
	TabID        tabID                   `json:"tabId"`
	LeafID       leafID                  `json:"leafId"`
	Title        orchd.Optional[string]  `json:"title"`
	Connected    bool                    `json:"connected"`
	Writable     bool                    `json:"writable"`
	LastOutputAt orchd.Optional[float64] `json:"lastOutputAt"`
}

// orcaServerStatus is the status returned by Orca's status command.
type orcaServerStatus struct {
	Running bool                   `json:"running"`
	Version orchd.Optional[string] `json:"version"`
}

// orcaCommandError is a failed Orca command with its stable wire error code.
type orcaCommandError struct {
	Code    orchd.Optional[string]
	Message string
}

func (e *orcaCommandError) Error() string { return e.Message }

// orcaExecutor runs one Orca command.
type orcaExecutor = backends.PlexerExecutor

type cli struct {
	ctx      context.Context
	executor orcaExecutor
	now      func() time.Time
	cache    map[string]backends.CliCacheEntry
}

// isGoneHandleCode reports whether code is one of Orca's terminal-handle errors that require refreshing inventory.
func isGoneHandleCode(code string) bool {
	switch code {
	case "terminal_handle_stale", "terminal_gone", "terminal_not_found":
		return true
	}
	return false
}

// inputRetry is the retry policy for Orca input commands: every failure but a gone terminal is retried.
func inputRetry() *types.RetryPolicy {
	policy := backends.RetryPolicyFor(func(err error) bool {
		var commandError *orcaCommandError
		if errors.As(err, &commandError) && commandError.Code.Set {
			return !isGoneHandleCode(commandError.Code.Value)
		}
		return true
	})
	return &policy
}

// orcaBinary returns the Orca executable name on an operating system.
func orcaBinary(os orchd.HostOs) string {
	if os == orchd.HostOsLinux {
		return "orca-ide"
	}
	return "orca"
}

// createOrcaCli creates an Orca CLI backed by the supplied process runner. observe is told of every
// attempt to run Orca.
func createOrcaCli(ctx context.Context, runner run.Runner, now func() time.Time, observe func(types.ToolExecRecord)) *cli {
	return &cli{ctx: ctx, executor: backends.RunnerPlexerExecutor(runner, now, observe), now: now, cache: map[string]backends.CliCacheEntry{}}
}

// newOrcaCli creates an Orca CLI using a supplied executor.
func newOrcaCli(ctx context.Context, executor orcaExecutor, now func() time.Time) *cli {
	return &cli{ctx: ctx, executor: executor, now: now, cache: map[string]backends.CliCacheEntry{}}
}

func withJSON(args []string) []string {
	result := make([]string, 0, len(args)+1)
	for _, arg := range args {
		if arg != "--json" {
			result = append(result, arg)
		}
	}
	return append(result, "--json")
}
func envelope(output string) (json.RawMessage, orchd.Optional[string], error) {
	var record map[string]json.RawMessage
	if err := json.Unmarshal([]byte(output), &record); err != nil {
		return nil, orchd.Optional[string]{}, &orcaCommandError{Message: "orca returned an invalid JSON response"}
	}
	var ok bool
	if raw, exists := record["ok"]; !exists || json.Unmarshal(raw, &ok) != nil || record["id"] == nil {
		return nil, orchd.Optional[string]{}, &orcaCommandError{Message: "orca returned a non-envelope response"}
	}
	if !ok {
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(record["error"], &nested); err != nil {
			return nil, orchd.Optional[string]{}, &orcaCommandError{Message: "orca returned an invalid error response"}
		}
		code := rawString(nested["code"])
		message := rawString(nested["message"])
		text := "orca command failed"
		if message.Set {
			text = message.Value
		}
		return nil, code, &orcaCommandError{Code: code, Message: text}
	}
	result, exists := record["result"]
	if !exists {
		return nil, orchd.Optional[string]{}, &orcaCommandError{Message: "orca envelope has no result"}
	}
	return result, orchd.Optional[string]{}, nil
}
func (c *cli) run(args []string, ms int, policy types.RetryPolicy) (json.RawMessage, error) {
	output, err := backends.RunPlexer(c.ctx, c.executor, orcaBinary(host.HostOsCurrent()), "orca", withJSON(args), ms, policy)
	if err != nil {
		return nil, err
	}
	result, _, err := envelope(output)
	return result, err
}
func (c *cli) read(args []string, policy types.RetryPolicy) (json.RawMessage, error) {
	return backends.CachedRead(c.cache, c.now, args, func() (json.RawMessage, error) {
		return c.run(args, backends.PlexerListMs, policy)
	})
}
func (c *cli) mutation(args []string, timeout *int, policy *types.RetryPolicy) (json.RawMessage, error) {
	clear(c.cache)
	ms := backends.PlexerCommandMs
	if timeout != nil {
		ms = *timeout
	}
	selected := types.RetryPolicy{Retryable: retry.EachError}
	if policy != nil {
		selected = *policy
	}
	return c.run(args, ms, selected)
}
func (c *cli) json(args []string) (json.RawMessage, error) {
	return c.read(args, types.RetryPolicy{Retryable: retry.EachError})
}
func (c *cli) ack(args []string, policy *types.RetryPolicy) error {
	_, err := c.mutation(args, nil, policy)
	return err
}
func (c *cli) version() orchd.Optional[string] {
	out, err := c.Exec([]string{"--version"}, nil)
	if err != nil {
		return orchd.Optional[string]{}
	}
	return shared.ExtractVersion(out)
}
func (c *cli) serverStatus() (orcaServerStatus, error) {
	raw, err := c.read([]string{"status"}, types.RetryPolicy{Attempts: 1, Backoff: 1, Retryable: retry.EachError})
	if err != nil {
		var commandError *orcaCommandError
		if errors.As(err, &commandError) && !commandError.Code.Set {
			return orcaServerStatus{Running: false}, nil
		}
		return orcaServerStatus{}, err
	}
	var row map[string]json.RawMessage
	if json.Unmarshal(raw, &row) != nil || row == nil {
		return orcaServerStatus{}, errors.New("orca status returned invalid response")
	}
	return orcaServerStatus{Running: true, Version: rawString(row["appVersion"])}, nil
}
func (c *cli) terminals(worktree orchd.Optional[string]) ([]orcaTerminal, error) {
	args := []string{"terminal", "list"}
	if worktree.Set {
		args = append(args, "--worktree", worktree.Value)
	}
	raw, err := c.read(args, types.RetryPolicy{Retryable: retry.EachError})
	if err != nil {
		return nil, err
	}
	var result struct {
		Terminals []json.RawMessage `json:"terminals"`
	}
	if json.Unmarshal(raw, &result) != nil || result.Terminals == nil {
		return nil, errors.New("orca terminal list returned invalid response")
	}
	return keepUsableOrcaTerminals(result.Terminals), nil
}

// keepUsableOrcaTerminals decodes each raw terminal and keeps the ones with every identifying field set.
func keepUsableOrcaTerminals(items []json.RawMessage) []orcaTerminal {
	terminals := make([]orcaTerminal, 0, len(items))
	for _, item := range items {
		var terminal orcaTerminal
		if json.Unmarshal(item, &terminal) == nil && terminal.Handle != "" && terminal.WorktreeID != "" && terminal.WorktreePath != "" && terminal.Branch != "" && terminal.TabID != "" && terminal.LeafID != "" {
			terminals = append(terminals, terminal)
		}
	}
	return terminals
}
func (c *cli) Exec(args []string, options *types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
	selected := backends.PlexerExecOptions()
	if options != nil {
		selected = *options
	}
	out, err := c.executor(c.ctx, orcaBinary(host.HostOsCurrent()), args, selected, types.RetryPolicy{Retryable: retry.EachError})
	if err != nil {
		return "", fmt.Errorf("%s", backends.BuildCommandFailure("orca", args, backends.ToolErrorDetail(backends.ToolErrorRecordFromError(err))))
	}
	return out, nil
}
func rawString(raw json.RawMessage) orchd.Optional[string] {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return orchd.Optional[string]{}
	}
	return orchd.Some(value)
}
