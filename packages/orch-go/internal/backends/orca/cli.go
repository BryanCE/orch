package orca

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// OrcaTerminal is one terminal row from terminal list.
type OrcaTerminal struct {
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

// OrcaServerStatus is the status returned by Orca's status command.
type OrcaServerStatus struct {
	Running bool    `json:"running"`
	Version *string `json:"version"`
}

// OrcaCommandError is a failed Orca command with its stable wire error code.
type OrcaCommandError struct {
	Code    *string
	Message string
}

func (e *OrcaCommandError) Error() string { return e.Message }

// OrcaExecutor runs one Orca command.
type OrcaExecutor func(ctx context.Context, command string, args []string, options types.ExecFileSyncOptionsWithStringEncoding, policy types.RetryPolicy) (string, error)

// OrcaSchema validates a decoded Orca JSON value.
type OrcaSchema func(json.RawMessage) (any, error)

// OrcaCli exposes Orca command operations.
type OrcaCli interface {
	JSON([]string, OrcaSchema) (any, error)
	Ack([]string, *int, *types.RetryPolicy) error
	Version() *string
	ServerStatus() (OrcaServerStatus, error)
	Reachable() (bool, error)
	Terminals(*string) ([]OrcaTerminal, error)
	Exec([]string, *types.ExecFileSyncOptionsWithStringEncoding) (string, error)
}

type cli struct {
	ctx      context.Context
	executor OrcaExecutor
	now      func() time.Time
	cache    map[string]cacheEntry
}
type cacheEntry struct {
	at    time.Time
	value json.RawMessage
}

// GoneHandleCodes are Orca's terminal-handle errors that require refreshing inventory.
var GoneHandleCodes = map[string]struct{}{
	"terminal_handle_stale": {},
	"terminal_gone":         {},
	"terminal_not_found":    {},
}

// OrcaInputRetry is the retry policy for Orca input commands.
var OrcaInputRetry = types.RetryPolicy{
	Attempts: backends.DefaultToolRetry.Attempts,
	DelayMs:  backends.DefaultToolRetry.DelayMs,
	Backoff:  backends.DefaultToolRetry.Backoff,
	Retryable: func(err error) bool {
		var commandError *OrcaCommandError
		if errors.As(err, &commandError) && commandError.Code != nil {
			_, gone := GoneHandleCodes[*commandError.Code]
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

// CreateOrcaCli creates an Orca CLI backed by the supplied process runner.
func CreateOrcaCli(ctx context.Context, runner run.Runner, now func() time.Time) OrcaCli {
	if now == nil {
		now = time.Now
	}
	executor := func(ctx context.Context, command string, args []string, options types.ExecFileSyncOptionsWithStringEncoding, policy types.RetryPolicy) (string, error) {
		if policy.Attempts == 0 {
			policy = backends.DefaultToolRetry
		}
		return backends.RunTool(command, args, policy, options, func(binary string, argv []string, _ types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
			out, err := runner(ctx, run.Command{Name: binary, Args: argv})
			return string(out), err
		}, nil, now, nil)
	}
	return &cli{ctx: ctx, executor: executor, now: now, cache: make(map[string]cacheEntry)}
}

// NewOrcaCli creates an Orca CLI using a supplied executor.
func NewOrcaCli(ctx context.Context, executor OrcaExecutor, now func() time.Time) OrcaCli {
	if now == nil {
		now = time.Now
	}
	return &cli{ctx: ctx, executor: executor, now: now, cache: make(map[string]cacheEntry)}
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
		return nil, nil, &OrcaCommandError{Message: "orca returned an invalid JSON response"}
	}
	var ok bool
	if raw, exists := record["ok"]; !exists || json.Unmarshal(raw, &ok) != nil || record["id"] == nil {
		return nil, nil, &OrcaCommandError{Message: "orca returned a non-envelope response"}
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
		return nil, code, &OrcaCommandError{Code: code, Message: text}
	}
	result, exists := record["result"]
	if !exists {
		return nil, nil, &OrcaCommandError{Message: "orca envelope has no result"}
	}
	return result, nil, nil
}
func (c *cli) read(args []string, policy types.RetryPolicy) (json.RawMessage, error) {
	key := strings.Join(args, " ")
	if cached, ok := c.cache[key]; ok && c.now().Sub(cached.at) < time.Duration(config.PlexerTimeouts.ListCacheMs)*time.Millisecond {
		return cached.value, nil
	}
	output, err := c.executor(c.ctx, OrcaBinary(), withJSON(args), backends.PlexerExecOptions(config.PlexerTimeouts.ListMs), policy)
	if err != nil {
		return nil, errors.New(backends.BuildCommandFailure("orca", args, backends.ToolErrorDetail(errorRecord(err))))
	}
	result, _, err := envelope(output)
	if err != nil {
		return nil, err
	}
	c.cache[key] = cacheEntry{at: c.now(), value: result}
	return result, nil
}
func (c *cli) mutation(args []string, timeout *int, policy *types.RetryPolicy) (json.RawMessage, error) {
	clear(c.cache)
	ms := config.PlexerTimeouts.CommandMs
	if timeout != nil {
		ms = *timeout
	}
	selected := types.RetryPolicy{}
	if policy != nil {
		selected = *policy
	}
	output, err := c.executor(c.ctx, OrcaBinary(), withJSON(args), backends.PlexerExecOptions(ms), selected)
	if err != nil {
		return nil, errors.New(backends.BuildCommandFailure("orca", args, backends.ToolErrorDetail(errorRecord(err))))
	}
	result, _, err := envelope(output)
	return result, err
}
func (c *cli) JSON(args []string, schema OrcaSchema) (any, error) {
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
func (c *cli) ServerStatus() (OrcaServerStatus, error) {
	raw, err := c.read([]string{"status"}, types.RetryPolicy{Attempts: 1, Backoff: 1})
	if err != nil {
		var commandError *OrcaCommandError
		if errors.As(err, &commandError) && commandError.Code == nil {
			return OrcaServerStatus{Running: false}, nil
		}
		return OrcaServerStatus{}, err
	}
	var row map[string]json.RawMessage
	if json.Unmarshal(raw, &row) != nil || row == nil {
		return OrcaServerStatus{}, errors.New("orca status returned invalid response")
	}
	return OrcaServerStatus{Running: true, Version: rawString(row["appVersion"])}, nil
}
func (c *cli) Reachable() (bool, error) { status, err := c.ServerStatus(); return status.Running, err }
func (c *cli) Terminals(worktree *string) ([]OrcaTerminal, error) {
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
	terminals := make([]OrcaTerminal, 0, len(result.Terminals))
	for _, item := range result.Terminals {
		var terminal OrcaTerminal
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
		return "", fmt.Errorf("%s", backends.BuildCommandFailure("orca", args, backends.ToolErrorDetail(errorRecord(err))))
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
func errorRecord(err error) map[string]any {
	result := map[string]any{"message": err.Error()}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		result["status"] = float64(exit.ExitCode())
		result["stderr"] = string(exit.Stderr)
	}
	return result
}
