package tmux_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

func TestNoTmuxServerParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/tmux/cli.ts") {
		switch call.Fn {
		case "noTmuxServer":
			value := toolErrorRecordArg(t, parity.Arg[json.RawMessage](t, call, 0))
			parity.Same(t, call, tmux.NoServerDetail(backends.ToolErrorDetail(value)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func toolErrorRecordArg(t *testing.T, raw json.RawMessage) backends.ToolErrorRecord {
	t.Helper()
	record, err := backends.ToolErrorRecordFromJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	return record
}

func TestTmuxCommands(t *testing.T) {
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) { return []byte("%1\t80\t24\t0\t0\n"), nil }}
	backend := testBackend(recorder.Run, func(string) string { return "" })
	got, err := tmux.WindowPaneRects(context.Background(), backend.Runner(), backend.Observe(), backend.Now(), "@2")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].PaneID != "%1" || got[0].Rect.Width != 80 || got[0].Rect.Height != 24 {
		t.Fatalf("rects = %#v", got)
	}
	if len(recorder.Calls) != 1 || recorder.Calls[0].Name != "tmux" {
		t.Fatalf("calls = %#v", recorder.Calls)
	}
	if recorder.Calls[0].Args[0] != "list-panes" || recorder.Calls[0].Args[2] != "@2" {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestTmuxFailureAndBestEffort(t *testing.T) {
	failure := errors.New("no server running")
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) { return nil, failure }}
	backend := testBackend(recorder.Run, func(string) string { return "" })
	if got := tmux.BestEffortTmux(context.Background(), backend.Runner(), backend.Observe(), backend.Now(), []string{"list-panes"}); got.Set {
		t.Fatalf("best effort = %q", got.Value)
	}
	if _, err := tmux.ExecTmux(context.Background(), backend.Runner(), backend.Observe(), backend.Now(), []string{"list-panes"}); err == nil {
		t.Fatal("ExecTmux succeeded")
	}
}
