package orca

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// orcaTerminal is one terminal row from terminal list.
type orcaTerminal struct {
	Handle       string   `json:"handle"`
	PtyID        *string  `json:"ptyId"`
	WorktreeID   string   `json:"worktreeId"`
	WorktreePath string   `json:"worktreePath"`
	Branch       string   `json:"branch"`
	TabID        string   `json:"tabId"`
	LeafID       string   `json:"leafId"`
	Title        *string  `json:"title"`
	Connected    bool     `json:"connected"`
	Writable     bool     `json:"writable"`
	LastOutputAt *float64 `json:"lastOutputAt"`
}

// orcaServerStatus is the status returned by Orca's status command.
type orcaServerStatus struct {
	Running bool    `json:"running"`
	Version *string `json:"version"`
}

// orcaCommandError is a failed Orca command with its stable wire error code.
type orcaCommandError struct {
	Code    *string
	Message string
}

func (e *orcaCommandError) Error() string { return e.Message }

// orcaExecutor runs one Orca command.
type orcaExecutor = backends.PlexerExecutor

// orcaSchema validates a decoded Orca JSON value.
type orcaSchema func(json.RawMessage) (any, error)

// orcaCli exposes Orca command operations.
type orcaCli interface {
	JSON([]string, orcaSchema) (any, error)
	Ack([]string, *int, *types.RetryPolicy) error
	Version() *string
	ServerStatus() (orcaServerStatus, error)
	Reachable() (bool, error)
	Terminals(*string) ([]orcaTerminal, error)
	Exec([]string, *types.ExecFileSyncOptionsWithStringEncoding) (string, error)
}

type cli struct {
	ctx      context.Context
	executor orcaExecutor
	now      func() time.Time
	cache    map[string]backends.CliCacheEntry
}

// goneHandleCodes are Orca's terminal-handle errors that require refreshing inventory.
var goneHandleCodes = map[string]struct{}{
	"terminal_handle_stale": {},
	"terminal_gone":         {},
	"terminal_not_found":    {},
}

// orcaInputRetry is the retry policy for Orca input commands.
var orcaInputRetry = types.RetryPolicy{
	Attempts: backends.DefaultToolRetry.Attempts,
	DelayMs:  backends.DefaultToolRetry.DelayMs,
	Backoff:  backends.DefaultToolRetry.Backoff,
	Retryable: func(err error) bool {
		var commandError *orcaCommandError
		if errors.As(err, &commandError) && commandError.Code != nil {
			_, gone := goneHandleCodes[*commandError.Code]
			return !gone
		}
		return true
	},
}

// OrcaBinary returns the Orca executable name for this operating system.
func OrcaBinary() string {
	if runtime.GOOS == "linux" {
		return "orca-ide"
	}
	return "orca"
}

// createOrcaCli creates an Orca CLI backed by the supplied process runner.
func createOrcaCli(ctx context.Context, runner run.Runner, now func() time.Time) orcaCli {
	now = backends.DefaultCliNow(now)
	return &cli{ctx: ctx, executor: backends.RunnerPlexerExecutor(runner, now), now: now, cache: backends.NewCliCache()}
}

// newOrcaCli creates an Orca CLI using a supplied executor.
func newOrcaCli(ctx context.Context, executor orcaExecutor, now func() time.Time) orcaCli {
	now = backends.DefaultCliNow(now)
	return &cli{ctx: ctx, executor: executor, now: now, cache: backends.NewCliCache()}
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
func envelope(output string) (json.RawMessage, *string, error) {
	var record map[string]json.RawMessage
	if err := json.Unmarshal([]byte(output), &record); err != nil {
		return nil, nil, &orcaCommandError{Message: "orca returned an invalid JSON response"}
	}
	var ok bool
	if raw, exists := record["ok"]; !exists || json.Unmarshal(raw, &ok) != nil || record["id"] == nil {
		return nil, nil, &orcaCommandError{Message: "orca returned a non-envelope response"}
	}
	if !ok {
		var nested map[string]json.RawMessage
		_ = json.Unmarshal(record["error"], &nested)
		code := rawString(nested["code"])
		message := rawString(nested["message"])
		text := "orca command failed"
		if message != nil {
			text = *message
		}
		return nil, code, &orcaCommandError{Code: code, Message: text}
	}
	result, exists := record["result"]
	if !exists {
		return nil, nil, &orcaCommandError{Message: "orca envelope has no result"}
	}
	return result, nil, nil
}
func (c *cli) run(args []string, ms int, policy types.RetryPolicy) (json.RawMessage, error) {
	output, err := backends.RunPlexer(c.ctx, c.executor, OrcaBinary(), "orca", withJSON(args), ms, policy)
	if err != nil {
		return nil, err
	}
	result, _, err := envelope(output)
	return result, err
}
func (c *cli) read(args []string, policy types.RetryPolicy) (json.RawMessage, error) {
	return backends.CachedRead(c.cache, c.now, args, func() (json.RawMessage, error) {
		return c.run(args, backends.PlexerTimeouts.ListMs, policy)
	})
}
func (c *cli) mutation(args []string, timeout *int, policy *types.RetryPolicy) (json.RawMessage, error) {
	clear(c.cache)
	ms := backends.PlexerTimeouts.CommandMs
	if timeout != nil {
		ms = *timeout
	}
	selected := types.RetryPolicy{}
	if policy != nil {
		selected = *policy
	}
	return c.run(args, ms, selected)
}
func (c *cli) JSON(args []string, schema orcaSchema) (any, error) {
	raw, err := c.read(args, types.RetryPolicy{})
	if err != nil {
		return nil, err
	}
	value, err := schema(raw)
	if err != nil {
		return nil, fmt.Errorf("orca %s answered an unexpected shape: %s", strings.Join(args, " "), err)
	}
	return value, nil
}
func (c *cli) Ack(args []string, timeout *int, policy *types.RetryPolicy) error {
	_, err := c.mutation(args, timeout, policy)
	return err
}
func (c *cli) Version() *string {
	out, err := c.Exec([]string{"--version"}, nil)
	if err != nil {
		return nil
	}
	return shared.ExtractVersion(out)
}
func (c *cli) ServerStatus() (orcaServerStatus, error) {
	raw, err := c.read([]string{"status"}, types.RetryPolicy{Attempts: 1, Backoff: 1})
	if err != nil {
		var commandError *orcaCommandError
		if errors.As(err, &commandError) && commandError.Code == nil {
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
func (c *cli) Reachable() (bool, error) { status, err := c.ServerStatus(); return status.Running, err }
func (c *cli) Terminals(worktree *string) ([]orcaTerminal, error) {
	args := []string{"terminal", "list"}
	if worktree != nil {
		args = append(args, "--worktree", *worktree)
	}
	raw, err := c.read(args, types.RetryPolicy{})
	if err != nil {
		return nil, err
	}
	var result struct {
		Terminals []json.RawMessage `json:"terminals"`
	}
	if json.Unmarshal(raw, &result) != nil || result.Terminals == nil {
		return nil, errors.New("orca terminal list returned invalid response")
	}
	terminals := make([]orcaTerminal, 0, len(result.Terminals))
	for _, item := range result.Terminals {
		var terminal orcaTerminal
		if json.Unmarshal(item, &terminal) == nil && terminal.Handle != "" && terminal.WorktreeID != "" && terminal.WorktreePath != "" && terminal.Branch != "" && terminal.TabID != "" && terminal.LeafID != "" {
			terminals = append(terminals, terminal)
		}
	}
	return terminals, nil
}
func (c *cli) Exec(args []string, options *types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
	selected := backends.PlexerExecOptions()
	if options != nil {
		selected = *options
	}
	out, err := c.executor(c.ctx, OrcaBinary(), args, selected, types.RetryPolicy{})
	if err != nil {
		return "", fmt.Errorf("%s", backends.BuildCommandFailure("orca", args, backends.ToolErrorDetail(backends.ToolErrorRecord(err))))
	}
	return out, nil
}
func rawString(raw json.RawMessage) *string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return nil
	}
	return &value
}
