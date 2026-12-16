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
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// goneHandleCodes are herdr's own codes for handles that no longer exist.
func goneHandleCodes() map[string]struct{} {
	return map[string]struct{}{"pane_not_found": {}, "agent_not_found": {}}
}

// inputRetry is the retry policy for herdr input commands: every failure but a gone handle is retried.
func inputRetry() *types.RetryPolicy {
	policy := backends.RetryPolicyFor(func(err error) bool {
		code := herdrErrorCode(err)
		_, gone := goneHandleCodes()[code.Value]
		return !code.Set || !gone
	})
	return &policy
}

// herdrCommandError is a failed herdr command, carrying the code herdr answered with.
type herdrCommandError struct {
	Code    orchd.Optional[string]
	Message string
}

func (e *herdrCommandError) Error() string { return e.Message }

// herdrExecutor executes a herdr command with its options and retry policy.
type herdrExecutor = backends.PlexerExecutor

// herdrServerStatus is the status returned by herdr's server command.
type herdrServerStatus struct {
	Running            bool                   `json:"running"`
	Version            orchd.Optional[string] `json:"version"`
	Socket             orchd.Optional[string] `json:"socket"`
	EndpointCompatible orchd.Optional[bool]   `json:"endpointCompatible"`
}

// herdrCLI runs commands through the Herdr CLI.
type herdrCLI struct {
	ctx      context.Context
	executor herdrExecutor
	now      func() time.Time
	cache    map[string]backends.CliCacheEntry
}

// CreateHerdrCli creates a herdr CLI backed by the supplied process runner. observe is told of every
// attempt to run herdr.
func CreateHerdrCli(ctx context.Context, runner run.Runner, now func() time.Time, observe func(types.ToolExecRecord)) herdrCLI {
	return herdrCLI{ctx: ctx, executor: backends.RunnerPlexerExecutor(runner, now, observe), now: now, cache: map[string]backends.CliCacheEntry{}}
}

// newHerdrCli creates a herdr CLI using a supplied executor, useful when the command boundary is already adapted.
func newHerdrCli(ctx context.Context, executor herdrExecutor, now func() time.Time) herdrCLI {
	return herdrCLI{ctx: ctx, executor: executor, now: now, cache: map[string]backends.CliCacheEntry{}}
}

func (c *herdrCLI) herdr(args []string, policy types.RetryPolicy) (json.RawMessage, error) {
	return backends.CachedRead(c.cache, c.now, args, func() (json.RawMessage, error) {
		output, err := backends.RunPlexer(c.ctx, c.executor, "herdr", "herdr", args, backends.PlexerListMs, policy)
		if err != nil {
			return nil, err
		}
		return backends.DecodeJSONOutput(output)
	})
}

// list runs a herdr read and decodes its unwrapped result as T. A reply that does not decode, or
// that complete rejects, is "herdr <args> answered an unexpected shape".
func list[T any](c *herdrCLI, args []string, complete func(T) bool) (T, error) {
	var value T
	raw, err := c.herdr(args, types.RetryPolicy{Retryable: retry.EachError})
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal(unwrapResult(raw), &value); err != nil || !complete(value) {
		return value, fmt.Errorf("herdr %s answered an unexpected shape", strings.Join(args, " "))
	}
	return value, nil
}

func (c *herdrCLI) herdrOutput(args []string, timeoutMs *int, policy types.RetryPolicy) (string, error) {
	clear(c.cache)
	timeout := backends.PlexerCommandMs
	if timeoutMs != nil {
		timeout = *timeoutMs
	}
	output, err := c.executor(c.ctx, "herdr", args, backends.PlexerExecOptions(timeout), policy)
	if err != nil {
		return "", &herdrCommandError{Code: herdrErrorCode(err), Message: backends.BuildCommandFailure("herdr", args, backends.ToolErrorDetail(backends.ToolErrorRecordFromError(err)))}
	}
	return output, nil
}

func (c *herdrCLI) JSON(args []string) (json.RawMessage, error) {
	output, err := c.herdrOutput(args, nil, types.RetryPolicy{Retryable: retry.EachError})
	if err != nil {
		return nil, err
	}
	value, err := backends.DecodeJSONOutput(output)
	if err != nil {
		return nil, err
	}
	return unwrapResult(value), nil
}

func (c *herdrCLI) ack(args []string, policy *types.RetryPolicy) error {
	selected := types.RetryPolicy{Retryable: retry.EachError}
	if policy != nil {
		selected = *policy
	}
	_, err := c.herdrOutput(args, nil, selected)
	return err
}
func (c *herdrCLI) Answer(args []string, timeoutMs *int) (string, error) {
	return c.herdrOutput(args, timeoutMs, types.RetryPolicy{Retryable: retry.EachError})
}
func (c *herdrCLI) StartAgent(args []string, agentArgs []string) error {
	fullArgs := append([]string{}, args...)
	fullArgs = append(fullArgs, "--timeout", fmt.Sprint(backends.PlexerAgentStartMs))
	if len(agentArgs) > 0 {
		fullArgs = append(fullArgs, "--")
		fullArgs = append(fullArgs, agentArgs...)
	}
	clear(c.cache)
	policy := types.RetryPolicy{Attempts: 5, DelayMs: 500, Backoff: 2, Retryable: func(err error) bool { return herdrErrorCode(err) == orchd.Some("agent_pane_busy") }}
	_, err := c.executor(c.ctx, "herdr", fullArgs, backends.PlexerExecOptions(backends.PlexerAgentStartMs+backends.PlexerCommandMs), policy)
	if err != nil && herdrErrorCode(err) == orchd.Some("agent_not_ready") {
		return nil
	}
	if err != nil {
		return errors.New(backends.BuildCommandFailure("herdr", fullArgs, backends.ToolErrorDetail(backends.ToolErrorRecordFromError(err))))
	}
	return nil
}
func (c *herdrCLI) Version() orchd.Optional[string] {
	output, err := c.Exec([]string{"--version"}, nil)
	if err != nil {
		return orchd.Optional[string]{}
	}
	return shared.ExtractVersion(output)
}
func (c *herdrCLI) serverStatus() (herdrServerStatus, error) {
	raw, err := c.herdr([]string{"status", "server", "--json"}, types.RetryPolicy{Attempts: 1, DelayMs: 0, Backoff: 1, Retryable: retry.EachError})
	if err != nil {
		return herdrServerStatus{}, err
	}
	var record map[string]json.RawMessage
	if err := json.Unmarshal(unwrapResult(raw), &record); err != nil || record == nil {
		return herdrServerStatus{}, errors.New("herdr status server returned invalid response")
	}
	status := herdrServerStatus{Running: rawBool(record["running"])}
	status.Version = rawString(record["version"])
	status.Socket = rawString(record["socket"])
	status.EndpointCompatible = rawOptionalBool(record["endpoint_compatible"])
	return status, nil
}
func (c *herdrCLI) Reachable() (bool, error) { _, err := c.Panes(); return err == nil, err }
func (c *herdrCLI) Panes() ([]herdrPane, error) {
	value, err := list(c, []string{"pane", "list"}, func(v paneListReply) bool { return v.Panes != nil })
	if err != nil {
		return nil, err
	}
	return value.Panes, nil
}
func (c *herdrCLI) Names() (map[types.PlacedHandle]string, error) {
	value, err := list(c, []string{"agent", "list"}, func(v agentListReply) bool { return v.Agents != nil })
	if err != nil {
		return nil, err
	}
	result := make(map[types.PlacedHandle]string)
	for _, agent := range value.Agents {
		if agent.PaneID.Set && agent.PaneID.Value != "" && agent.Name.Set && agent.Name.Value != "" {
			result[agent.PaneID.Value] = agent.Name.Value
		}
	}
	return result, nil
}
func (c *herdrCLI) Tabs() (map[string]herdrTab, error) {
	value, err := list(c, []string{"tab", "list"}, func(v tabListReply) bool { return v.Tabs != nil })
	if err != nil {
		return nil, err
	}
	result := make(map[string]herdrTab)
	for _, tab := range value.Tabs {
		result[tab.TabID] = tab
	}
	return result, nil
}
func (c *herdrCLI) shownPanes() ([]types.PlacedHandle, error) {
	value, err := list(c, []string{"api", "snapshot"}, func(v shownPanesReply) bool { return v.Snapshot.Workspaces != nil && v.Snapshot.Layouts != nil })
	if err != nil {
		return nil, err
	}
	active := make(map[string]bool)
	for _, workspace := range value.Snapshot.Workspaces {
		if workspace.ActiveTabID.Set {
			active[workspace.ActiveTabID.Value] = true
		}
	}
	shown := make([]types.PlacedHandle, 0)
	for _, layout := range value.Snapshot.Layouts {
		if active[layout.TabID] && layout.FocusedPaneID.Set {
			shown = append(shown, layout.FocusedPaneID.Value)
		}
	}
	return shown, nil
}
func (c *herdrCLI) Exec(args []string, options *types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
	selected := backends.PlexerExecOptions()
	if options != nil {
		selected = *options
	}
	output, err := c.executor(c.ctx, "herdr", args, selected, types.RetryPolicy{Retryable: retry.EachError})
	if err != nil {
		return "", errors.New(backends.BuildCommandFailure("herdr", args, backends.ToolErrorDetail(backends.ToolErrorRecordFromError(err))))
	}
	return output, nil
}

func herdrErrorCode(err error) orchd.Optional[string] {
	var structured interface{ Stderr() []byte }
	if errors.As(err, &structured) {
		var record map[string]json.RawMessage
		if json.Unmarshal(structured.Stderr(), &record) == nil {
			var nested map[string]json.RawMessage
			if json.Unmarshal(record["error"], &nested) == nil {
				var code string
				if json.Unmarshal(nested["code"], &code) == nil {
					return orchd.Some(code)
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
					return orchd.Some(code)
				}
			}
		}
	}
	return orchd.Optional[string]{}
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
func rawString(raw json.RawMessage) orchd.Optional[string] {
	var value string
	ok := json.Unmarshal(raw, &value) == nil
	return orchd.Maybe(value, ok)
}
func rawBool(raw json.RawMessage) bool {
	var value bool
	return json.Unmarshal(raw, &value) == nil && value
}
func rawOptionalBool(raw json.RawMessage) orchd.Optional[bool] {
	var value bool
	ok := json.Unmarshal(raw, &value) == nil
	return orchd.Maybe(value, ok)
}
