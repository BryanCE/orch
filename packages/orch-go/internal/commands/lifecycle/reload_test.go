package lifecycle

import (
	"bytes"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func captureOut(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buffer bytes.Buffer
	previous := commands.Stdout
	previousCode := commands.ExitCode
	commands.Stdout = &buffer
	commands.ExitCode = 0
	t.Cleanup(func() { commands.Stdout = previous; commands.ExitCode = previousCode })
	return &buffer
}

func TestReportReloadsText(t *testing.T) {
	out := captureOut(t)
	reason := "boom"
	reportReloads([]reloadResult{{Handle: "a", OK: true}, {Handle: "b", OK: false, Reason: &reason}}, false)
	want := "RELOADED a\nFAILED b: boom\nSIGNALED settings\n"
	if out.String() != want || commands.ExitCode != 1 {
		t.Fatalf("got %q code %d", out.String(), commands.ExitCode)
	}
}

func TestReportReloadsJSON(t *testing.T) {
	out := captureOut(t)
	reportReloads([]reloadResult{{Handle: "a", OK: true}}, true)
	want := `{"results":[{"handle":"a","ok":true}],"ok":1,"total":1,"hard":false,"signaled":"settings"}` + "\n"
	if out.String() != want || commands.ExitCode != 0 {
		t.Fatalf("got %q", out.String())
	}
}

func TestRestartRequest(t *testing.T) {
	harness := "pi"
	request, err := restartRequest(types.AgentFlags{AdapterFlag: &harness}, nil)
	if err != nil {
		t.Fatal(err)
	}
	restart, err := request.AsRestart()
	if err != nil {
		t.Fatal(err)
	}
	if restart.Verb != orchd.Restart || restart.Harness == nil || *restart.Harness != harness || restart.Form != nil {
		t.Fatalf("got %+v", restart)
	}
}

func TestRestartLine(t *testing.T) {
	outcome := wire.LifecycleResult{}
	if got := restartLine("w", outcome); got != "restarted w.\n" {
		t.Fatalf("got %q", got)
	}
	outcome.Bridge = true
	if got := restartLine("w", outcome); !strings.HasSuffix(got, "bridge live.\n") {
		t.Fatalf("got %q", got)
	}
}

func TestReasonOf(t *testing.T) {
	reason := "x"
	if reasonOf(&reason, "y") != "x" || reasonOf(nil, "y") != "y" {
		t.Fatal("reasonOf")
	}
}
