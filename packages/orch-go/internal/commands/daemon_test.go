package commands

import (
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGovernanceFlags(t *testing.T) {
	flags := cli.ParsedFlags{Switches: map[string]bool{"--steal": true}, Singles: map[string]string{"--space": "s1"}}
	got := GovernanceFlags(flags)
	if !got.Steal || !got.CrossSpace {
		t.Fatalf("both flags given: %+v", got)
	}
	if got := GovernanceFlags(cli.ParsedFlags{}); got != (types.WriteGovernance{}) {
		t.Fatalf("no flags given: %+v", got)
	}
}

func TestConfirmEndsHeld(t *testing.T) {
	zero, two, one := int64(0), int64(2), int64(1)
	if err := confirmEndsHeld("stop", &zero, false); err != nil {
		t.Fatalf("none held: %v", err)
	}
	if err := confirmEndsHeld("stop", &two, true); err != nil {
		t.Fatalf("confirmed: %v", err)
	}
	err := confirmEndsHeld("reload", &two, false)
	want := "orchd holds 2 agents, and a reload ends every one. Run 'orch daemon reload --yes' to reload it anyway."
	if err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}
	err = confirmEndsHeld("update", &one, false)
	want = "orchd holds 1 agent, and an update ends it. Run 'orch update --yes' to update anyway."
	if err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}
	err = confirmEndsHeld("stop", nil, false)
	if err == nil || !strings.HasPrefix(err.Error(), "orchd did not answer, so how many agents it holds is unknown, and a stop ends every one.") {
		t.Fatalf("got %v", err)
	}
}

func TestJSONTextAndReportDaemonDown(t *testing.T) {
	if got := orchjson.Text(map[string]string{"a": "<b>"}, false); got != `{"a":"<b>"}` {
		t.Fatalf("got %s", got)
	}
	var out strings.Builder
	saved := Stdout
	Stdout = outputpkg.New(&out)
	defer func() { Stdout = saved; ExitCode = 0 }()
	reportDaemonDown(true, "not running")
	if out.String() != `{"running":false,"reason":"not running"}`+"\n" || ExitCode != 1 {
		t.Fatalf("got %q exit %d", out.String(), ExitCode)
	}
	if got := endedText(nil); got != "" {
		t.Fatalf("got %q", got)
	}
}
