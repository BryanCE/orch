package close_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle/close"
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReportCloseWritesTheJSONPayload(t *testing.T) {
	sweep := close.CloseSweep{results: []close.CloseOutcome{}, closed: []string{}}
	var err error
	got := commandstest.Capture(commands.Stdout, func() {
		err = close.ReportClose(context.Background(), types.DaemonClient{}, sweep, close.CloseFlags{json: true})
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\"closed\":[],\"results\":[],\"requested\":0,\"ok\":0,\"stream\":false}\n"; got != want {
		t.Fatalf("payload = %q, want %q", got, want)
	}
}

func TestReportCloseSaysWhenNoFleetAgentsRemain(t *testing.T) {
	sweep := close.CloseSweep{results: []close.CloseOutcome{}, closed: []string{}}
	got := commandstest.Capture(commands.Stdout, func() {
		_ = close.ReportClose(context.Background(), types.DaemonClient{}, sweep, close.CloseFlags{all: true})
	})
	if got != "No fleet agents to close.\n" {
		t.Fatalf("report = %q", got)
	}
}

func TestCmdCloseNeedsATargetOrAll(t *testing.T) {
	if err := close.CmdClose(context.Background(), types.Services{}, nil); err == nil {
		t.Fatal("close without a target or --all was accepted")
	}
}

func TestCmdAbortNeedsATarget(t *testing.T) {
	if err := close.CmdAbort(context.Background(), types.Services{}, nil); err == nil {
		t.Fatal("abort without a target was accepted")
	}
}
