package lifecycle_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// quietLogger is a logger that drops every record.
type quietLogger struct{ types.Logger }

func (quietLogger) Error(string, ...types.LogField) {}

func chromeOf(t *testing.T, source string) orchd.RenameResult {
	t.Helper()
	var outcome orchd.RenameResult
	if err := json.Unmarshal([]byte(source), &outcome); err != nil {
		t.Fatal(err)
	}
	return outcome
}

func TestRenamedLine(t *testing.T) {
	renamed := chromeOf(t, `{"chrome":"renamed","chromeError":null}`)
	if got := lifecycle.RenamedLine("old", "new", renamed); got != "Renamed old → new." {
		t.Fatalf("RenamedLine = %q", got)
	}
	failed := chromeOf(t, `{"chrome":"failed","chromeError":"no border"}`)
	if got := lifecycle.RenamedLine("old", "new", failed); got != "Renamed old → new (pane border NOT updated)." {
		t.Fatalf("RenamedLine = %q", got)
	}
}

func TestRenameAgentRefusesAnUnmanagedAgent(t *testing.T) {
	var resolved commands.ResolvedLifecycle
	if err := json.Unmarshal([]byte(`{"key":"k1","view":null}`), &resolved); err != nil {
		t.Fatal(err)
	}
	var outcome *orchd.RenameResult
	var err error
	var buffer bytes.Buffer
	out := output.New(&buffer)
	outcome, err = lifecycle.RenameAgent(context.Background(), out, types.DaemonClient{Logger: quietLogger{}}, resolved, "new", types.WriteGovernance{})
	if err != nil || outcome != nil {
		t.Fatalf("RenameAgent = %v, %v", outcome, err)
	}
	want := "orch rename: k1 is not an orch-spawned agent; use --pane to relabel the pane.\n"
	if got := buffer.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteRenameOutput(t *testing.T) {
	renamed := chromeOf(t, `{"chrome":"renamed","chromeError":null}`)
	failed := chromeOf(t, `{"chrome":"failed","chromeError":"no border"}`)
	var view orchd.AgentView
	cases := []struct {
		label     string
		paneLabel bool
		json      bool
		outcome   orchd.RenameResult
		view      *orchd.AgentView
		want      string
	}{
		{"json", false, true, renamed, &view, "{\"target\":\"%3\",\"key\":\"k1\",\"name\":\"new\",\"paneLabel\":false,\"renamed\":true,\"chrome\":\"renamed\",\"chromeError\":null}\n"},
		{"managed", false, false, renamed, &view, "Renamed old → new.\n"},
		{"pane", true, false, failed, &view, "Set old's pane label to \"new\" (pane border NOT updated).\n"},
		{"unmanaged", false, false, renamed, nil, "%3 → named \"new\".\n"},
	}
	for _, c := range cases {
		var buffer bytes.Buffer
		out := output.New(&buffer)
		lifecycle.WriteRenameOutput(out, "old", "%3", "k1", "new", c.paneLabel, c.json, c.outcome, c.view)
		if got := buffer.String(); got != c.want {
			t.Errorf("%s: output = %q, want %q", c.label, got, c.want)
		}
	}
}

func TestCmdRenameNeedsATargetAndAName(t *testing.T) {
	if err := lifecycle.CmdRename(context.Background(), output.New(&bytes.Buffer{}), types.Services{}, []string{"only-a-target"}); err == nil {
		t.Fatal("rename without a name was accepted")
	}
}
