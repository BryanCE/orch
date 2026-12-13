package log

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/log.ts") {
		switch call.Fn {
		case "isLogLevel":
			value := parity.Arg[any](t, call, 0)
			parity.Same(t, call, IsLogLevel(value))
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
	now := func() float64 { return 12 }
	logger := CreateLogger(types.LoggerOptions{File: file, Level: types.LogLevelInfo, Proc: types.LogProcOrchd, Now: now}, types.LogContext{})
	logger.Info("ready", nil, nil)
	got := ReadLogRecords(types.OrchDir(file[:len(file)-len("/orch.log")]), RecordFilter{})
	if len(got) != 1 || got[0].Event != "ready" || got[0].At != 12 {
		t.Fatalf("records = %#v", got)
	}
}
