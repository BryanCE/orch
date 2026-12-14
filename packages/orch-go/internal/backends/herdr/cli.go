package herdr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// GoneHandleCodes are herdr's own codes for handles that no longer exist.
var GoneHandleCodes = map[string]struct{}{"pane_not_found": {}, "agent_not_found": {}}

// HerdrInputRetry is the retry policy for herdr input commands.
var HerdrInputRetry = types.RetryPolicy{
	Attempts: backends.DefaultToolRetry.Attempts,
	DelayMs:  backends.DefaultToolRetry.DelayMs,
	Backoff:  backends.DefaultToolRetry.Backoff,
	Retryable: func(err error) bool {
		code := herdrErrorCode(err)
		return code == nil || func() bool { _, gone := GoneHandleCodes[*code]; return !gone }()
	},
}

// HerdrCommandError is a failed herdr command, carrying the code herdr answered with.
type HerdrCommandError struct {
	Code    *string
	Message string
}

func (e *HerdrCommandError) Error() string { return e.Message }

// HerdrExecutor executes a herdr command with its options and retry policy.
type HerdrExecutor = backends.PlexerExecutor

// HerdrSchema validates and parses a JSON response from herdr.
type HerdrSchema func(value json.RawMessage) (any, error)

// HerdrCli exposes the herdr command operations used by the adapter.
type HerdrCli interface {
	JSON(args []string, schema HerdrSchema) (any, error)
	Ack(args []string, timeoutMs *int, policy *types.RetryPolicy) error
	Answer(args []string, timeoutMs *int) (string, error)
	StartAgent(args []string, agentArgs []string) error
	Version() *string
	ServerStatus() (HerdrServerStatus, error)
	Reachable() (bool, error)
	Panes() ([]HerdrPane, error)
	Names() (map[string]string, error)
	Tabs() (map[string]HerdrTab, error)
	ShownPanes() ([]string, error)
	Exec(args []string, options *types.ExecFileSyncOptionsWithStringEncoding) (string, error)
}

// HerdrServerStatus is the status returned by herdr's server command.
type HerdrServerStatus struct {
	Running            bool    `json:"running"`
	Version            *string `json:"version"`
	Socket             *string `json:"socket"`
	EndpointCompatible *bool   `json:"endpointCompatible"`
}

type cli struct {
	ctx      context.Context
	executor HerdrExecutor
	now      func() time.Time
	cache    map[string]backends.CliCacheEntry
}

// CreateHerdrCli creates a herdr CLI backed by the supplied process runner.
func CreateHerdrCli(ctx context.Context, runner run.Runner, now func() time.Time) HerdrCli {
	if now == nil {
		now = time.Now
	}
	return &cli{ctx: ctx, executor: backends.RunnerPlexerExecutor(runner, now), now: now, cache: map[string]backends.CliCacheEntry{}}
}

// NewHerdrCli creates a herdr CLI using a supplied executor, useful when the command boundary is already adapted.
func NewHerdrCli(ctx context.Context, executor HerdrExecutor, now func() time.Time) HerdrCli {
	if now == nil {
		now = time.Now
	}
	return &cli{ctx: ctx, executor: executor, now: now, cache: map[string]backends.CliCacheEntry{}}
}

func (c *cli) herdr(args []string, policy types.RetryPolicy) (json.RawMessage, error) {
	return backends.CachedRead(c.cache, c.now, args, func() (json.RawMessage, error) {
		output, err := c.executor(c.ctx, "herdr", args, backends.PlexerExecOptions(config.PlexerTimeouts.ListMs), policy)
		if err != nil {
			return nil, errors.New(backends.BuildCommandFailure("herdr", args, backends.ToolErrorDetail(backends.ToolErrorRecord(err))))
		}
		var value json.RawMessage
		if err := json.Unmarshal([]byte(output), &value); err != nil {
			return nil, err
		}
		return value, nil
	})
}

// list runs a herdr read and decodes its unwrapped result as T. A reply that does not decode, or
// that complete rejects, is "herdr <args> answered an unexpected shape".
func list[T any](c *cli, args []string, complete func(T) bool) (T, error) {
	var value T
	raw, err := c.herdr(args, types.RetryPolicy{})
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal(unwrapResult(raw), &value); err != nil || !complete(value) {
		return value, fmt.Errorf("herdr %s answered an unexpected shape", strings.Join(args, " "))
	}
	return value, nil
}

func (c *cli) herdrOutput(args []string, timeoutMs *int, policy types.RetryPolicy) (string, error) {
	clear(c.cache)
	timeout := config.PlexerTimeouts.CommandMs
	if timeoutMs != nil {
		timeout = *timeoutMs
	}
	output, err := c.executor(c.ctx, "herdr", args, backends.PlexerExecOptions(timeout), policy)
	if err != nil {
		return "", &HerdrCommandError{Code: herdrErrorCode(err), Message: backends.BuildCommandFailure("herdr", args, backends.ToolErrorDetail(backends.ToolErrorRecord(err)))}
	}
	return output, nil
}

func (c *cli) JSON(args []string, schema HerdrSchema) (any, error) {
	output, err := c.herdrOutput(args, nil, types.RetryPolicy{})
	if err != nil {
		return nil, err
	}
	var value json.RawMessage
	if err := json.Unmarshal([]byte(output), &value); err != nil {
		return nil, err
	}
	value = unwrapResult(value)
	parsed, err := schema(value)
	if err != nil {
		return nil, &HerdrCommandError{Message: fmt.Sprintf("herdr %s answered an unexpected shape: %s", strings.Join(args, " "), err)}
	}
	return parsed, nil
}

func (c *cli) Ack(args []string, timeoutMs *int, policy *types.RetryPolicy) error {
	selected := types.RetryPolicy{}
	if policy != nil {
		selected = *policy
	}
	_, err := c.herdrOutput(args, timeoutMs, selected)
	return err
}
func (c *cli) Answer(args []string, timeoutMs *int) (string, error) {
	return c.herdrOutput(args, timeoutMs, types.RetryPolicy{})
}
func (c *cli) StartAgent(args []string, agentArgs []string) error {
	fullArgs := append([]string{}, args...)
	fullArgs = append(fullArgs, "--timeout", fmt.Sprint(config.PlexerTimeouts.AgentStartMs))
	if len(agentArgs) > 0 {
		fullArgs = append(fullArgs, "--")
		fullArgs = append(fullArgs, agentArgs...)
	}
	clear(c.cache)
	policy := types.RetryPolicy{Attempts: 5, DelayMs: 500, Backoff: 2, Retryable: func(err error) bool { return herdrErrorCode(err) != nil && *herdrErrorCode(err) == "agent_pane_busy" }}
	_, err := c.executor(c.ctx, "herdr", fullArgs, backends.PlexerExecOptions(config.PlexerTimeouts.AgentStartMs+config.PlexerTimeouts.CommandMs), policy)
	if err != nil && herdrErrorCode(err) != nil && *herdrErrorCode(err) == "agent_not_ready" {
		return nil
	}
	if err != nil {
		return errors.New(backends.BuildCommandFailure("herdr", fullArgs, backends.ToolErrorDetail(backends.ToolErrorRecord(err))))
	}
	return nil
}
func (c *cli) Version() *string {
	output, err := c.Exec([]string{"--version"}, nil)
	if err != nil {
		return nil
	}
	return shared.ExtractVersion(output)
}
func (c *cli) ServerStatus() (HerdrServerStatus, error) {
	raw, err := c.herdr([]string{"status", "server", "--json"}, types.RetryPolicy{Attempts: 1, DelayMs: 0, Backoff: 1})
	if err != nil {
		return HerdrServerStatus{}, err
	}
	var record map[string]json.RawMessage
	if err := json.Unmarshal(unwrapResult(raw), &record); err != nil || record == nil {
		return HerdrServerStatus{}, errors.New("herdr status server returned invalid response")
	}
	status := HerdrServerStatus{Running: rawBool(record["running"])}
	status.Version = rawString(record["version"])
	status.Socket = rawString(record["socket"])
	status.EndpointCompatible = rawBoolPtr(record["endpoint_compatible"])
	return status, nil
}
func (c *cli) Reachable() (bool, error) { _, err := c.Panes(); return err == nil, err }
func (c *cli) Panes() ([]HerdrPane, error) {
	value, err := list(c, []string{"pane", "list"}, func(v PaneListReply) bool { return v.Panes != nil })
	if err != nil {
		return nil, err
	}
	return value.Panes, nil
}
func (c *cli) Names() (map[string]string, error) {
	value, err := list(c, []string{"agent", "list"}, func(v AgentListReply) bool { return v.Agents != nil })
	if err != nil {
		return nil, err
	}
	result := make(map[string]string)
	for _, agent := range value.Agents {
		if agent.PaneID != nil && *agent.PaneID != "" && agent.Name != nil && *agent.Name != "" {
			result[*agent.PaneID] = *agent.Name
		}
	}
	return result, nil
}
func (c *cli) Tabs() (map[string]HerdrTab, error) {
	value, err := list(c, []string{"tab", "list"}, func(v TabListReply) bool { return v.Tabs != nil })
	if err != nil {
		return nil, err
	}
	result := make(map[string]HerdrTab)
	for _, tab := range value.Tabs {
		result[tab.TabID] = tab
	}
	return result, nil
}
func (c *cli) ShownPanes() ([]string, error) {
	value, err := list(c, []string{"api", "snapshot"}, func(v ShownPanesReply) bool { return v.Snapshot.Workspaces != nil && v.Snapshot.Layouts != nil })
	if err != nil {
		return nil, err
	}
	active := make(map[string]bool)
	for _, workspace := range value.Snapshot.Workspaces {
		if workspace.ActiveTabID != nil {
			active[*workspace.ActiveTabID] = true
		}
	}
	shown := make([]string, 0)
	for _, layout := range value.Snapshot.Layouts {
		if active[layout.TabID] && layout.FocusedPaneID != nil {
			shown = append(shown, *layout.FocusedPaneID)
		}
	}
	return shown, nil
}
func (c *cli) Exec(args []string, options *types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
	selected := backends.PlexerExecOptions()
	if options != nil {
		selected = *options
	}
	output, err := c.executor(c.ctx, "herdr", args, selected, types.RetryPolicy{})
	if err != nil {
		return "", errors.New(backends.BuildCommandFailure("herdr", args, backends.ToolErrorDetail(backends.ToolErrorRecord(err))))
	}
	return output, nil
}

func herdrErrorCode(err error) *string {
	var structured interface{ Stderr() []byte }
	if errors.As(err, &structured) {
		var record map[string]json.RawMessage
		if json.Unmarshal(structured.Stderr(), &record) == nil {
			var nested map[string]json.RawMessage
			if json.Unmarshal(record["error"], &nested) == nil {
				var code string
				if json.Unmarshal(nested["code"], &code) == nil {
					return &code
				}
			}
		}
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		var record map[string]json.RawMessage
		if json.Unmarshal(exit.Stderr, &record) == nil {
			var nested map[string]json.RawMessage
			if json.Unmarshal(record["error"], &nested) == nil {
				var code string
				if json.Unmarshal(nested["code"], &code) == nil {
					return &code
				}
			}
		}
	}
	return nil
}
func unwrapResult(raw json.RawMessage) json.RawMessage {
	var record map[string]json.RawMessage
	if json.Unmarshal(raw, &record) == nil {
		if result, ok := record["result"]; ok {
			return result
		}
	}
	return raw
}
func rawString(raw json.RawMessage) *string {
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return &value
	}
	return nil
}
func rawBool(raw json.RawMessage) bool { var value bool; _ = json.Unmarshal(raw, &value); return value }
func rawBoolPtr(raw json.RawMessage) *bool {
	var value bool
	if json.Unmarshal(raw, &value) != nil {
		return nil
	}
	return &value
}
