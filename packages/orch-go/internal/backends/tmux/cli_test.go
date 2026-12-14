package tmux

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

func TestNoTmuxServerParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/tmux/cli.ts") {
		var value any
		if len(call.Args) > 0 {
			value = parity.Arg[any](t, call, 0)
		}
		switch call.Fn {
		case "noTmuxServer":
			parity.Same(t, call, noServerDetail(backends.ToolErrorDetail(value)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestTmuxCommands(t *testing.T) {
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) { return []byte("%1\t80\t24\t0\t0\n"), nil }}
	got, err := windowPaneRects(context.Background(), recorder.Run, nil, "@2")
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
	if got := bestEffortTmux(context.Background(), recorder.Run, nil, []string{"list-panes"}); got != nil {
		t.Fatalf("best effort = %q", *got)
	}
	if _, err := execTmux(context.Background(), recorder.Run, nil, []string{"list-panes"}); err == nil {
		t.Fatal("ExecTmux succeeded")
	}
}
