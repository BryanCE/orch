package backends_test

import (
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestToolExecParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/tool-exec.ts") {
		checkToolExecCall(t, call)
	}
}

// checkToolExecCall compares one recorded tool-exec call against the Go result for the same function.
func checkToolExecCall(t *testing.T, call parity.Call) {
	switch call.Fn {
	case "observeToolExec":
		checkObservedToolExec(t, call)
	case "plexerExecOptions":
		checkPlexerExecOptions(t, call)
	case "toolErrorDetail":
		parity.Same(t, call, backends.ToolErrorDetail(toolErrorRecordArg(t, call.Args[0])))
	case "defaultRetry":
		parity.Same(t, call, backends.RetryPolicyFor(retry.EachError))
	case "runTool":
		checkRunToolCall(t, call)
	case "runToolBestEffort":
		checkRunToolBestEffortCall(t, call)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

// checkObservedToolExec checks that RunTool reports one observed attempt to its observer.
func checkObservedToolExec(t *testing.T, call parity.Call) {
	seen := 0
	_, err := backends.RunTool("tool", nil, types.RetryPolicy{Attempts: 1, Backoff: 1, Retryable: retry.EachError}, nil,
		func(string, []string, types.ExecFileSyncOptionsWithStringEncoding) (string, error) { return "", nil },
		func(types.ToolExecRecord) { seen++ }, time.Now, func(float64) {})
	if err != nil || seen != 1 {
		t.Fatalf("observer saw %d attempts, err = %v", seen, err)
	}
	parity.Same(t, call, "registered")
}

// checkPlexerExecOptions compares PlexerExecOptions with and without a timeout argument.
func checkPlexerExecOptions(t *testing.T, call parity.Call) {
	var timeout *int
	if len(call.Args) > 0 {
		value := parity.Arg[int](t, call, 0)
		timeout = &value
	}
	options := backends.PlexerExecOptions()
	if timeout != nil {
		options = backends.PlexerExecOptions(*timeout)
	}
	parity.Same(t, call, options)
}

// checkRunToolCall compares RunTool's output for a fixed executor that always answers "output".
func checkRunToolCall(t *testing.T, call parity.Call) {
	binary := parity.Arg[string](t, call, 0)
	args := parity.Arg[[]string](t, call, 1)
	got, err := backends.RunTool(binary, args, types.RetryPolicy{Attempts: 1, Backoff: 1, Retryable: retry.EachError}, nil, fixedOutputExecutor, func(types.ToolExecRecord) {}, time.Now, func(float64) {})
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, call, got)
}

// checkRunToolBestEffortCall compares RunToolBestEffort's output for a fixed executor that always answers "output".
func checkRunToolBestEffortCall(t *testing.T, call parity.Call) {
	binary := parity.Arg[string](t, call, 0)
	args := parity.Arg[[]string](t, call, 1)
	got := backends.RunToolBestEffort(binary, args, types.RetryPolicy{Attempts: 1, Backoff: 1, Retryable: retry.EachError}, nil, fixedOutputExecutor, func(types.ToolExecRecord) {}, time.Now, func(float64) {})
	parity.Same(t, call, got)
}

// fixedOutputExecutor stands in for the tool process and always answers "output".
func fixedOutputExecutor(string, []string, types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
	return "output", nil
}

func toolErrorRecordArg(t *testing.T, raw json.RawMessage) backends.ToolErrorRecord {
	t.Helper()
	record, err := backends.ToolErrorRecordFromJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	return record
}

func TestRunToolRetriesAndObserves(t *testing.T) {
	attempts := 0
	observed := []types.ToolExecRecord{}
	base := time.Unix(10, 0)
	clockCalls := 0
	got, err := backends.RunTool("tool", []string{"arg"}, types.RetryPolicy{Attempts: 2, DelayMs: 1, Backoff: 2, Retryable: retry.EachError}, nil,
		func(string, []string, types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
			attempts++
			if attempts == 1 {
				return "", errors.New("transient")
			}
			return "ok", nil
		}, func(record types.ToolExecRecord) { observed = append(observed, record) },
		func() time.Time { clockCalls++; return base.Add(time.Duration(clockCalls) * time.Millisecond) }, func(float64) {})
	if err != nil || got != "ok" || attempts != 2 || len(observed) != 2 || !observed[1].OK {
		t.Fatalf("got=%q err=%v attempts=%d observed=%#v", got, err, attempts, observed)
	}
}
