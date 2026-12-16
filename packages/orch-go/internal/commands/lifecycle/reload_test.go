package lifecycle_test

import (
	"bytes"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func captureOut(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buffer bytes.Buffer
	previous := commands.Stdout
	previousCode := commands.ExitCode
	commands.Stdout = outputpkg.New(&buffer)
	commands.ExitCode = 0
	t.Cleanup(func() { commands.Stdout = previous; commands.ExitCode = previousCode })
	return &buffer
}

func TestReportReloadsText(t *testing.T) {
	out := captureOut(t)
	reason := "boom"
	lifecycle.ReportReloads([]lifecycle.ReloadResult{{Handle: "a", OK: true}, {Handle: "b", OK: false, Reason: orchd.Some(reason)}}, false)
	want := "RELOADED a\nFAILED b: boom\nSIGNALED settings\n"
	if out.String() != want || commands.ExitCode != 1 {
		t.Fatalf("got %q code %d", out.String(), commands.ExitCode)
	}
}

func TestReportReloadsJSON(t *testing.T) {
	out := captureOut(t)
	lifecycle.ReportReloads([]lifecycle.ReloadResult{{Handle: "a", OK: true}}, true)
	want := `{"results":[{"handle":"a","ok":true}],"ok":1,"total":1,"hard":false,"signaled":"settings"}` + "\n"
	if out.String() != want || commands.ExitCode != 0 {
		t.Fatalf("got %q", out.String())
	}
}

func TestRestartRequest(t *testing.T) {
	harness := "pi"
	request, err := lifecycle.RestartRequest(types.AgentFlags{AdapterFlag: orchd.Some(harness)}, orchd.Optional[orchd.FormId]{})
	if err != nil {
		t.Fatal(err)
	}
	variant, err := request.Variant()
	if err != nil {
		t.Fatal(err)
	}
	switch restart := variant.(type) {
	case orchd.LifecycleRequestRestart:
		if restart.Verb != orchd.Restart || !restart.Harness.Set || restart.Harness.Value != harness || restart.Form.Set {
			t.Fatalf("got %+v", restart)
		}
	case orchd.LifecycleRequestReload:
		t.Fatalf("got a reload request, want a restart: %+v", restart)
	}
}

func TestRestartLine(t *testing.T) {
	outcome := wire.LifecycleResult{}
	if got := lifecycle.RestartLine("w", outcome); got != "restarted w.\n" {
		t.Fatalf("got %q", got)
	}
	outcome.Bridge = true
	if got := lifecycle.RestartLine("w", outcome); !strings.HasSuffix(got, "bridge live.\n") {
		t.Fatalf("got %q", got)
	}
}

func TestReasonOf(t *testing.T) {
	reason := "x"
	if orchd.Some(reason).Else("y").Value != "x" || (orchd.Optional[string]{}).Else("y").Value != "y" {
		t.Fatal("reasonOf")
	}
}
