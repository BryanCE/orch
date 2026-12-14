package backends

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PlexerExecOptions returns the options a plexer CLI runs with.
func PlexerExecOptions(timeoutMs ...int) types.ExecFileSyncOptionsWithStringEncoding {
	timeout := config.PlexerTimeouts.CommandMs
	if len(timeoutMs) > 0 {
		timeout = timeoutMs[0]
	}
	encodedTimeout, _ := json.Marshal(timeout)
	return types.ExecFileSyncOptionsWithStringEncoding{"encoding": json.RawMessage(`"utf8"`), "timeout": encodedTimeout, "stdio": json.RawMessage(`["ignore","pipe","pipe"]`)}
}

// DefaultToolRetry is the retry policy for external tools.
var DefaultToolRetry = types.RetryPolicy{Attempts: 4, DelayMs: 250, Backoff: 2}

var toolExecObserver func(types.ToolExecRecord)

// ObserveToolExec sets the observer notified for each external tool attempt.
func ObserveToolExec(observe func(types.ToolExecRecord)) {
	toolExecObserver = observe
}

// ToolOutputText converts a tool output value to text.
func ToolOutputText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []byte:
		return string(v)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
}

// ToolErrorDetail formats the useful detail of an external tool failure.
func ToolErrorDetail(value any) string {
	if record, ok := value.(map[string]any); ok {
		var parts []string
		if status, ok := record["status"].(float64); ok {
			parts = append(parts, fmt.Sprintf("exit status %v", status))
		}
		stderr := strings.TrimSpace(ToolOutputText(record["stderr"]))
		stdout := strings.TrimSpace(ToolOutputText(record["stdout"]))
		if stderr != "" {
			parts = append(parts, "stderr: "+stderr)
		}
		if stdout != "" {
			parts = append(parts, "stdout: "+stdout)
		}
		message, exists := record["message"]
		if !exists {
			message = record
		}
		parts = append(parts, ToolOutputText(message))
		return strings.Join(parts, "; ")
	}
	return ToolOutputText(value)
}

// RunTool runs an external tool command, retrying admitted failures.
type ToolExecFunc func(binary string, args []string, options types.ExecFileSyncOptionsWithStringEncoding) (string, error)

func RunTool(binary string, args []string, policy types.RetryPolicy, options types.ExecFileSyncOptionsWithStringEncoding, executor ToolExecFunc, observe func(types.ToolExecRecord), now func() time.Time, sleep func(float64)) (string, error) {
	if policy.Attempts == 0 {
		policy = DefaultToolRetry
	}
	if options == nil {
		options = PlexerExecOptions()
	}
	if now == nil {
		now = time.Now
	}
	if sleep == nil {
		sleep = func(ms float64) { time.Sleep(time.Duration(ms * float64(time.Millisecond))) }
	}
	attempt := int64(0)
	operation := func() (string, error) {
		attempt++
		started := now()
		if executor == nil {
			return "", fmt.Errorf("tool executor is not configured")
		}
		result, err := executor(binary, args, options)
		record := types.ToolExecRecord{Binary: binary, Args: args, Attempt: attempt, OK: err == nil, ElapsedMs: now().Sub(started).Milliseconds()}
		if toolExecObserver != nil {
			toolExecObserver(record)
		}
		if observe != nil {
			observe(record)
		}
		return result, err
	}
	return retry.RetryingSync(fmt.Sprintf("%s %s", binary, strings.Join(args, " ")), operation, policy, retry.Options[string]{Sleep: sleep})
}

// RunToolBestEffort answers nil instead of an execution error.
func RunToolBestEffort(binary string, args []string, policy types.RetryPolicy, options types.ExecFileSyncOptionsWithStringEncoding, executor ToolExecFunc, observe func(types.ToolExecRecord), now func() time.Time, sleep func(float64)) *string {
	result, err := RunTool(binary, args, policy, options, executor, observe, now, sleep)
	if err != nil {
		return nil
	}
	return &result
}

// PlexerExecutor runs one plexer CLI command under a retry policy: the seam a plexer's CLI runs every
// command through, so a test hands in its own.
type PlexerExecutor func(ctx context.Context, command string, args []string, options types.ExecFileSyncOptionsWithStringEncoding, policy types.RetryPolicy) (string, error)

// RunnerExec is the ToolExecFunc that runs a tool through runner, stopped after the "timeout" option's
// milliseconds when that is set, as execFileSync stops it.
func RunnerExec(ctx context.Context, runner run.Runner) ToolExecFunc {
	return func(binary string, argv []string, options types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
		var timeout int
		if encoded := options["timeout"]; len(encoded) > 0 {
			_ = json.Unmarshal(encoded, &timeout)
		}
		commandContext, cancel := ctx, context.CancelFunc(func() {})
		if timeout > 0 {
			commandContext, cancel = context.WithTimeout(ctx, time.Duration(timeout)*time.Millisecond)
		}
		defer cancel()
		output, err := runner(commandContext, run.Command{Name: binary, Args: argv})
		if err != nil {
			return "", err
		}
		return string(output), nil
	}
}

// RunnerPlexerExecutor is the PlexerExecutor a plexer CLI runs on by default: RunTool through runner, on
// DefaultToolRetry when the policy names no attempts.
func RunnerPlexerExecutor(runner run.Runner, now func() time.Time) PlexerExecutor {
	return func(ctx context.Context, command string, args []string, options types.ExecFileSyncOptionsWithStringEncoding, policy types.RetryPolicy) (string, error) {
		if policy.Attempts == 0 {
			policy = DefaultToolRetry
		}
		return RunTool(command, args, policy, options, RunnerExec(ctx, runner), nil, now, nil)
	}
}

// ToolErrorRecord is a failed tool run as ToolErrorDetail reads it: its message and, for a process that
// exited, its exit status and stderr.
func ToolErrorRecord(err error) map[string]any {
	record := map[string]any{"message": err.Error()}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		record["status"] = float64(exit.ExitCode())
		record["stderr"] = string(exit.Stderr)
	}
	return record
}
