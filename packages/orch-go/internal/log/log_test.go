package log

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/log.ts") {
		switch call.Fn {
		case "isLogLevel":
			parity.Same(t, call, IsLogLevel(parity.ArgText(t, call, 0)))
		case "logFile":
			dir := parity.Arg[string](t, call, 0)
			parity.Same(t, call, LogFile(types.OrchDir(dir)))
		case "readLogRecords":
			dir := parity.Arg[string](t, call, 0)
			parity.Same(t, call, ReadLogRecords(types.OrchDir(dir), RecordFilter{}))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

func TestLoggerWritesJSONLAndFilters(t *testing.T) {
	file := t.TempDir() + "/nested/orch.log"
	now := func() time.Time { return time.UnixMilli(12) }
	logger := CreateLogger(types.LoggerOptions{File: file, Level: types.LogLevelInfo, Proc: orchd.Orchd, Now: now})
	logger.Info("ready")
	got := ReadLogRecords(types.OrchDir(file[:len(file)-len("/orch.log")]), RecordFilter{})
	if len(got) != 1 || got[0].Event != "ready" || got[0].At != 12 {
		t.Fatalf("records = %#v", got)
	}
}

func TestLoggerWritesEachFieldKindAsItsJSONKind(t *testing.T) {
	dir := t.TempDir()
	logger := CreateLogger(types.LoggerOptions{File: LogFile(types.OrchDir(dir)), Level: types.LogLevelInfo, Proc: orchd.Cli, Now: time.Now}).ForAgent("a1")
	name := "n"
	logger.Info("kinds", Text("text", "x"), TextOrNull("absent", orchd.Optional[string]{}), TextOrNull("named", orchd.Some(name)), Int("int", 42), Number("number", 1.5),
		Bool("flag", true), Texts("list", []string{"a", "b"}), Err(errors.New("boom")), Null("nothing"), rawJSON("raw", json.RawMessage(`{"k":1}`)))
	raw, err := os.ReadFile(LogFile(types.OrchDir(dir)))
	if err != nil {
		t.Fatal(err)
	}
	want := `"fields":{"absent":null,"error":"boom","flag":true,"int":42,"list":["a","b"],"named":"n","nothing":null,"number":1.5,"raw":{"k":1},"text":"x"}`
	if !strings.Contains(string(raw), want) || !strings.Contains(string(raw), `"agentId":"a1"`) {
		t.Fatalf("record = %s, want it to hold %s", raw, want)
	}
}
