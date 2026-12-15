package backends

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PlexerExecOptions returns the options a plexer CLI runs with.
func PlexerExecOptions(timeoutMs ...int) types.ExecFileSyncOptionsWithStringEncoding {
	timeout := PlexerCommandMs
	if len(timeoutMs) > 0 {
		timeout = timeoutMs[0]
	}
	encodedTimeout := json.RawMessage(strconv.Itoa(timeout))
	return types.ExecFileSyncOptionsWithStringEncoding{"encoding": json.RawMessage(`"utf8"`), "timeout": encodedTimeout, "stdio": json.RawMessage(`["ignore","pipe","pipe"]`)}
}

// RetryPolicyFor is the retry policy for external tools; retryable says which failures it retries.
func RetryPolicyFor(retryable func(error) bool) types.RetryPolicy {
	return types.RetryPolicy{Attempts: 4, DelayMs: 250, Backoff: 2, Retryable: retryable}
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

// ToolErrorRecord is the fixed set of details read from a tool failure.
type ToolErrorRecord struct {
	Message  types.Null[string]  `json:"message"`
	Status   types.Null[float64] `json:"status"`
	Stderr   types.Null[string]  `json:"stderr"`
	Stdout   types.Null[string]  `json:"stdout"`
	original json.RawMessage
}

// ToolErrorRecordFromJSON decodes the fixed tool error fields once.
func ToolErrorRecordFromJSON(raw json.RawMessage) (ToolErrorRecord, error) {
	var record ToolErrorRecord
	if err := json.Unmarshal(raw, &record); err != nil {
		var message string
		if messageErr := json.Unmarshal(raw, &message); messageErr != nil {
			return ToolErrorRecord{}, fmt.Errorf("decode tool error record: %w", err)
		}
		record.Message = types.Null[string]{Set: true, Value: message}
	}
	record.original = raw
	return record, nil
}

// ToolErrorDetail formats the useful detail of an external tool failure.
func ToolErrorDetail(record ToolErrorRecord) string {
	var parts []string
	if record.Status.Set {
		parts = append(parts, fmt.Sprintf("exit status %v", record.Status.Value))
	}
	if stderr := strings.TrimSpace(record.Stderr.Value); stderr != "" {
		parts = append(parts, "stderr: "+stderr)
	}
	if stdout := strings.TrimSpace(record.Stdout.Value); stdout != "" {
		parts = append(parts, "stdout: "+stdout)
	}
	message := record.Message.Value
	if !record.Message.Set {
		message = string(record.original)
		if message == "" {
			encoded, err := json.Marshal(record)
			if err != nil {
				return ""
			}
			message = string(encoded)
		}
	}
	if message != "" {
		parts = append(parts, message)
	}
	return strings.Join(parts, "; ")
}

// ToolErrorRecordFromError maps a tool error to the fields its detail formatter reads.
func ToolErrorRecordFromError(err error) ToolErrorRecord {
	record := ToolErrorRecord{Message: types.Null[string]{Set: true, Value: err.Error()}}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		record.Status = types.Null[float64]{Set: true, Value: float64(exit.ExitCode())}
		record.Stderr = types.Null[string]{Set: true, Value: string(exit.Stderr)}
	}
	return record
}

// RunTool runs an external tool command, retrying admitted failures.
type toolExecFunc func(binary string, args []string, options types.ExecFileSyncOptionsWithStringEncoding) (string, error)

func RunTool(binary string, args []string, policy types.RetryPolicy, options types.ExecFileSyncOptionsWithStringEncoding, executor toolExecFunc, observe func(types.ToolExecRecord), now func() time.Time, sleep func(float64)) (string, error) {
	if policy.Attempts == 0 {
		policy = RetryPolicyFor(retry.EachError)
	}
	if options == nil {
		options = PlexerExecOptions()
	}
	attempt := int64(0)
	operation := func() (string, error) {
		attempt++
		started := now()
		result, err := executor(binary, args, options)
		record := types.ToolExecRecord{Binary: binary, Args: args, Attempt: attempt, OK: err == nil, ElapsedMs: now().Sub(started).Milliseconds()}
		observe(record)
		return result, err
	}
	return retry.RetryingSync(fmt.Sprintf("%s %s", binary, strings.Join(args, " ")), operation, policy, retry.Options[string]{Sleep: sleep})
}

// RunToolBestEffort answers nil instead of an execution error.
func RunToolBestEffort(binary string, args []string, policy types.RetryPolicy, options types.ExecFileSyncOptionsWithStringEncoding, executor toolExecFunc, observe func(types.ToolExecRecord), now func() time.Time, sleep func(float64)) *string {
	result, err := RunTool(binary, args, policy, options, executor, observe, now, sleep)
	if err != nil {
		return nil
	}
	return &result
}

// PlexerExecutor runs one plexer CLI command under a retry policy: the seam a plexer's CLI runs every
// command through, so a test hands in its own.
type PlexerExecutor func(ctx context.Context, command string, args []string, options types.ExecFileSyncOptionsWithStringEncoding, policy types.RetryPolicy) (string, error)

// RunnerExec is the toolExecFunc that runs a tool through runner, stopped after the "timeout" option's
// milliseconds when that is set, as execFileSync stops it.
func RunnerExec(ctx context.Context, runner run.Runner) toolExecFunc {
	return func(binary string, argv []string, options types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
		var timeout int
		if encoded := options["timeout"]; len(encoded) > 0 {
			if err := json.Unmarshal(encoded, &timeout); err != nil {
				return "", fmt.Errorf("decode plexer timeout: %w", err)
			}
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
// RetryPolicyFor when the policy names no attempts, with observe told of every attempt.
func RunnerPlexerExecutor(runner run.Runner, now func() time.Time, observe func(types.ToolExecRecord)) PlexerExecutor {
	return func(ctx context.Context, command string, args []string, options types.ExecFileSyncOptionsWithStringEncoding, policy types.RetryPolicy) (string, error) {
		if policy.Attempts == 0 {
			policy = RetryPolicyFor(retry.EachError)
		}
		return RunTool(command, args, policy, options, RunnerExec(ctx, runner), observe, now, util.Sleep)
	}
}
