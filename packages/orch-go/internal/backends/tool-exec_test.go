package backends

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestToolExecParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/tool-exec.ts") {
		switch call.Fn {
		case "observeToolExec":
			seen := 0
			_, err := RunTool("tool", nil, types.RetryPolicy{Attempts: 1, Backoff: 1, Retryable: retry.EachError}, nil,
				func(string, []string, types.ExecFileSyncOptionsWithStringEncoding) (string, error) { return "", nil },
				func(types.ToolExecRecord) { seen++ }, time.Now, func(float64) {})
			if err != nil || seen != 1 {
				t.Fatalf("observer saw %d attempts, err = %v", seen, err)
			}
			parity.Same(t, call, "registered")
		case "plexerExecOptions":
			var timeout *int
			if len(call.Args) > 0 {
				value := parity.Arg[int](t, call, 0)
				timeout = &value
			}
			options := PlexerExecOptions()
			if timeout != nil {
				options = PlexerExecOptions(*timeout)
			}
			parity.Same(t, call, options)
		case "toolOutputText":
			var value any
			if len(call.Args) > 0 {
				value = decodeArg(t, call.Args[0])
			}
			parity.Same(t, call, ToolOutputText(value))
		case "toolErrorDetail":
			parity.Same(t, call, ToolErrorDetail(toolErrorRecordArg(t, call.Args[0])))
		case "defaultRetry":
			parity.Same(t, call, RetryPolicyFor(retry.EachError))
		case "runTool":
			binary := parity.Arg[string](t, call, 0)
			args := parity.Arg[[]string](t, call, 1)
			executor := func(string, []string, types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
				return "output", nil
			}
			got, err := RunTool(binary, args, types.RetryPolicy{Attempts: 1, Backoff: 1, Retryable: retry.EachError}, nil, executor, func(types.ToolExecRecord) {}, time.Now, func(float64) {})
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "runToolBestEffort":
			binary := parity.Arg[string](t, call, 0)
			args := parity.Arg[[]string](t, call, 1)
			executor := func(string, []string, types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
				return "output", nil
			}
			got := RunToolBestEffort(binary, args, types.RetryPolicy{Attempts: 1, Backoff: 1, Retryable: retry.EachError}, nil, executor, func(types.ToolExecRecord) {}, time.Now, func(float64) {})
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func decodeArg(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func toolErrorRecordArg(t *testing.T, raw json.RawMessage) ToolErrorRecord {
	t.Helper()
	record, err := ToolErrorRecordFromJSON(raw)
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
	got, err := RunTool("tool", []string{"arg"}, types.RetryPolicy{Attempts: 2, DelayMs: 1, Backoff: 2, Retryable: retry.EachError}, nil,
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
