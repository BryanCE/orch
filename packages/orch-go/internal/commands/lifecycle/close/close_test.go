package close_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle/close"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReportCloseWritesTheJSONPayload(t *testing.T) {
	sweep := close.NewCloseSweep([]close.CloseOutcome{}, []string{})
	var buffer bytes.Buffer
	out := output.New(&buffer)
	err := close.ReportClose(context.Background(), out, types.DaemonClient{}, sweep, close.NewCloseFlags(false, false, true))
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\"closed\":[],\"results\":[],\"requested\":0,\"ok\":0,\"stream\":false}\n"; buffer.String() != want {
		t.Fatalf("payload = %q, want %q", buffer.String(), want)
	}
}

func TestReportCloseSaysWhenNoFleetAgentsRemain(t *testing.T) {
	sweep := close.NewCloseSweep([]close.CloseOutcome{}, []string{})
	var buffer bytes.Buffer
	out := output.New(&buffer)
	_ = close.ReportClose(context.Background(), out, types.DaemonClient{}, sweep, close.NewCloseFlags(true, false, false))
	if got := buffer.String(); got != "No fleet agents to close.\n" {
		t.Fatalf("report = %q", got)
	}
}

func TestCmdCloseNeedsATargetOrAll(t *testing.T) {
	if err := close.CmdClose(context.Background(), output.New(&bytes.Buffer{}), types.Services{}, nil); err == nil {
		t.Fatal("close without a target or --all was accepted")
	}
}

func TestCmdAbortNeedsATarget(t *testing.T) {
	if err := close.CmdAbort(context.Background(), output.New(&bytes.Buffer{}), types.Services{}, nil); err == nil {
		t.Fatal("abort without a target was accepted")
	}
}
