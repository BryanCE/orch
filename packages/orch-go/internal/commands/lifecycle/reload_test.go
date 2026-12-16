package lifecycle_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func captureOut() (*bytes.Buffer, *output.Output) {
	var buffer bytes.Buffer
	return &buffer, output.New(&buffer)
}

func TestReportReloadsText(t *testing.T) {
	buffer, out := captureOut()
	reason := "boom"
	err := lifecycle.ReportReloads(out, []lifecycle.ReloadResult{{Handle: "a", OK: true}, {Handle: "b", OK: false, Reason: orchd.Some(reason)}}, false)
	var status commands.ExitStatus
	want := "RELOADED a\nFAILED b: boom\nSIGNALED settings\n"
	if !errors.As(err, &status) || status != commands.ExitStatus(1) || buffer.String() != want {
		t.Fatalf("got %q, %v", buffer.String(), err)
	}
}

func TestReportReloadsJSON(t *testing.T) {
	buffer, out := captureOut()
	if err := lifecycle.ReportReloads(out, []lifecycle.ReloadResult{{Handle: "a", OK: true}}, true); err != nil {
		t.Fatal(err)
	}
	want := `{"results":[{"handle":"a","ok":true}],"ok":1,"total":1,"hard":false,"signaled":"settings"}` + "\n"
	if buffer.String() != want {
		t.Fatalf("got %q", buffer.String())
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
