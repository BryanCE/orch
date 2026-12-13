package close

import (
	"context"
	"io"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// captureStdout runs write and returns what it wrote to standard output.
func captureStdout(t *testing.T, write func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = writer
	write()
	os.Stdout = saved
	_ = writer.Close()
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestReportCloseWritesTheJSONPayload(t *testing.T) {
	sweep := closeSweep{results: []CloseOutcome{}, closed: []string{}}
	var err error
	got := captureStdout(t, func() {
		err = reportClose(context.Background(), types.DaemonClient{}, sweep, closeFlags{json: true})
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\"closed\":[],\"results\":[],\"requested\":0,\"ok\":0,\"stream\":false}\n"; got != want {
		t.Fatalf("payload = %q, want %q", got, want)
	}
}

func TestReportCloseSaysWhenNoFleetAgentsRemain(t *testing.T) {
	sweep := closeSweep{results: []CloseOutcome{}, closed: []string{}}
	got := captureStdout(t, func() {
		_ = reportClose(context.Background(), types.DaemonClient{}, sweep, closeFlags{all: true})
	})
	if got != "No fleet agents to close.\n" {
		t.Fatalf("report = %q", got)
	}
}

func TestCmdCloseNeedsATargetOrAll(t *testing.T) {
	if err := CmdClose(context.Background(), types.Services{}, nil); err == nil {
		t.Fatal("close without a target or --all was accepted")
	}
}

func TestCmdAbortNeedsATarget(t *testing.T) {
	if err := CmdAbort(context.Background(), types.Services{}, nil); err == nil {
		t.Fatal("abort without a target was accepted")
	}
}

func TestCompactJSON(t *testing.T) {
	if got := compactJSON([]byte("{ \"a\": 1 }")); got != "{\"a\":1}" {
		t.Fatalf("compactJSON = %q", got)
	}
}
