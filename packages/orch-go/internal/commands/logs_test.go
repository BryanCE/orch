package commands

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestParseLogOptions(t *testing.T) {
	got, err := parseLogOptions([]string{"--since", "10m", "--level", "warn", "--agent", "elk", "--dispatch", "d1", "--json"}, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if got.Since == nil || *got.Since != 400_000 || got.Level == nil || *got.Level != types.LogLevelWarn || got.Agent == nil || *got.Agent != "elk" || got.Dispatch == nil || *got.Dispatch != "d1" || !got.JSON {
		t.Fatalf("got = %+v", got)
	}
	empty, err := parseLogOptions(nil, 0)
	if err != nil || empty.Since != nil || empty.Level != nil || empty.Agent != nil || empty.JSON {
		t.Fatalf("empty = %+v, %v", empty, err)
	}
}

func TestParseLogOptionsRefusals(t *testing.T) {
	if _, err := parseLogOptions([]string{"--level", "loud"}, 0); err == nil || !strings.HasPrefix(err.Error(), "invalid --level value \"loud\"\nusage: orch logs") {
		t.Fatalf("err = %v", err)
	}
	if _, err := parseLogOptions([]string{"extra"}, 0); err == nil || !strings.HasPrefix(err.Error(), "usage: orch logs") {
		t.Fatalf("err = %v", err)
	}
	if _, err := parseLogOptions([]string{"--since", "soon"}, 0); err == nil {
		t.Fatal("a bad duration should fail")
	}
}

func TestRenderLogRecord(t *testing.T) {
	correlation := "c1"
	agent := "a1"
	fields := map[string]*any{}
	record := orchd.LogRecord{At: 1_000, Level: "info", Event: "spawn.done", CorrelationId: &correlation, AgentId: &agent, Fields: &fields}
	got, err := renderLogRecord(record)
	if err != nil || got != "1970-01-01T00:00:01.000Z info spawn.done [c1] [agent=a1] {}" {
		t.Fatalf("got %q, %v", got, err)
	}
	bare, err := renderLogRecord(orchd.LogRecord{At: 0, Level: "error", Event: "boom"})
	if err != nil || bare != "1970-01-01T00:00:00.000Z error boom" {
		t.Fatalf("bare %q, %v", bare, err)
	}
}
