package log_test

import (
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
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
			parity.Same(t, call, log.IsLogLevel(parity.ArgText(t, call, 0)))
		case "logFile":
			dir := parity.Arg[string](t, call, 0)
			parity.Same(t, call, log.LogFile(types.OrchDir(dir)))
		case "readLogRecords":
			dir := parity.Arg[string](t, call, 0)
			parity.Same(t, call, log.ReadLogRecords(types.OrchDir(dir), log.RecordFilter{}))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

func TestLoggerWritesJSONLAndFilters(t *testing.T) {
	file := t.TempDir() + "/nested/orch.log"
	now := func() time.Time { return time.UnixMilli(12) }
	logger := log.CreateLogger(types.LoggerOptions{File: file, Level: types.LogLevelInfo, Proc: orchd.Orchd, Now: now})
	logger.Info("ready")
	got := log.ReadLogRecords(types.OrchDir(file[:len(file)-len("/orch.log")]), log.RecordFilter{})
	if len(got) != 1 || got[0].Event != "ready" || got[0].At != 12 {
		t.Fatalf("records = %#v", got)
	}
}

func TestLoggerWritesEachFieldKindAsItsJSONKind(t *testing.T) {
	dir := t.TempDir()
	logger := log.CreateLogger(types.LoggerOptions{File: log.LogFile(types.OrchDir(dir)), Level: types.LogLevelInfo, Proc: orchd.Cli, Now: time.Now}).ForAgent("a1")
	name := "n"
	logger.Info("kinds", log.Text("text", "x"), log.TextOrNull("absent", orchd.Optional[string]{}), log.TextOrNull("named", orchd.Some(name)), log.Int("int", 42), log.Number("number", 1.5),
		log.Bool("flag", true), log.Texts("list", []string{"a", "b"}), log.Err(errors.New("boom")), log.Null("nothing"), log.RawJSON("raw", json.RawMessage(`{"k":1}`)))
	raw, err := os.ReadFile(log.LogFile(types.OrchDir(dir)))
	if err != nil {
		t.Fatal(err)
	}
	want := `"fields":{"absent":null,"error":"boom","flag":true,"int":42,"list":["a","b"],"named":"n","nothing":null,"number":1.5,"raw":{"k":1},"text":"x"}`
	if !strings.Contains(string(raw), want) || !strings.Contains(string(raw), `"agentId":"a1"`) {
		t.Fatalf("record = %s, want it to hold %s", raw, want)
	}
}
