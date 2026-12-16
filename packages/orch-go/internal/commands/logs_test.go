package commands_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestParseLogOptions(t *testing.T) {
	got, err := commands.ParseLogOptions([]string{"--since", "10m", "--level", "warn", "--agent", "elk", "--dispatch", "d1", "--json"}, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	checkFullLogOptions(t, got)
	empty, err := commands.ParseLogOptions(nil, 0)
	checkEmptyLogOptions(t, empty, err)
}

// checkFullLogOptions fails the test unless every option from a complete flag set was parsed.
func checkFullLogOptions(t *testing.T, got types.LogOptions) {
	t.Helper()
	if !got.Since.Set || got.Since.Value != 400_000 || got.Level != types.LogLevelWarn || !got.Agent.Set || got.Agent.Value != "elk" || !got.Dispatch.Set || got.Dispatch.Value != "d1" || !got.JSON {
		t.Fatalf("got = %+v", got)
	}
}

// checkEmptyLogOptions fails the test unless parsing no flags left every option unset.
func checkEmptyLogOptions(t *testing.T, empty types.LogOptions, err error) {
	t.Helper()
	if err != nil || empty.Since.Set || empty.Level != "" || empty.Agent.Set || empty.JSON {
		t.Fatalf("empty = %+v, %v", empty, err)
	}
}

func TestParseLogOptionsRefusals(t *testing.T) {
	if _, err := commands.ParseLogOptions([]string{"--level", "loud"}, 0); err == nil || !strings.HasPrefix(err.Error(), "invalid --level value \"loud\"\nusage: orch logs") {
		t.Fatalf("err = %v", err)
	}
	if _, err := commands.ParseLogOptions([]string{"extra"}, 0); err == nil || !strings.HasPrefix(err.Error(), "usage: orch logs") {
		t.Fatalf("err = %v", err)
	}
	if _, err := commands.ParseLogOptions([]string{"--since", "soon"}, 0); err == nil {
		t.Fatal("a bad duration should fail")
	}
}

func TestRenderLogRecord(t *testing.T) {
	fields := map[string]*any{}
	record := orchd.LogRecord{At: 1_000, Level: "info", Event: "spawn.done", CorrelationId: "c1", AgentId: "a1", Fields: fields}
	got, err := commands.RenderLogRecord(record)
	if err != nil || got != "1970-01-01T00:00:01.000Z info spawn.done [c1] [agent=a1] {}" {
		t.Fatalf("got %q, %v", got, err)
	}
	bare, err := commands.RenderLogRecord(orchd.LogRecord{At: 0, Level: "error", Event: "boom"})
	if err != nil || bare != "1970-01-01T00:00:00.000Z error boom" {
		t.Fatalf("bare %q, %v", bare, err)
	}
}
