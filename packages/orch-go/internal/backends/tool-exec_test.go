package backends_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"

	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// checkToolExecCall compares one recorded tool-exec call against the Go result for the same function.

// checkObservedToolExec checks that RunTool reports one observed attempt to its observer.

// checkPlexerExecOptions compares PlexerExecOptions with and without a timeout argument.

// checkRunToolCall compares RunTool's output for a fixed executor that always answers "output".

// checkRunToolBestEffortCall compares RunToolBestEffort's output for a fixed executor that always answers "output".

// fixedOutputExecutor stands in for the tool process and always answers "output".

func TestRunToolRetriesAndObserves(t *testing.T) {
	attempts := 0
	observed := []types.ToolExecRecord{}
	base := time.Unix(10, 0)
	clockCalls := 0
	got, err := backends.RunTool(context.Background(), "tool", []string{"arg"}, types.RetryPolicy{Attempts: 2, DelayMs: 1, Backoff: 2, Retryable: retry.EachError}, nil,
		func(string, []string, types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
			attempts++
			if attempts == 1 {
				return "", errors.New("transient")
			}
			return "ok", nil
		}, func(record types.ToolExecRecord) { observed = append(observed, record) },
		func() time.Time { clockCalls++; return base.Add(time.Duration(clockCalls) * time.Millisecond) })
	if err != nil || got != "ok" || attempts != 2 || len(observed) != 2 || !observed[1].OK {
		t.Fatalf("got=%q err=%v attempts=%d observed=%#v", got, err, attempts, observed)
	}
}
