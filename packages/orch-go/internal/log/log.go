// Package log writes and reads orch's structured JSONL diagnosis log.
package log

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RecordFilter selects log records whose supplied fields all agree.
type RecordFilter struct {
	Since    *float64
	Level    *types.LogLevel
	Agent    *string
	Dispatch *string
}

// LogFile returns the log file in an orch directory.
func LogFile(dir types.OrchDir) string { return filepath.Join(string(dir), "orch.log") }

// IsLogLevel reports whether value is a declared log severity.
func IsLogLevel(value any) bool {
	text, ok := value.(string)
	return ok && types.LogLevel(text).Valid()
}

// ReadLogRecords returns valid records oldest first; malformed lines are skipped.
func ReadLogRecords(dir types.OrchDir, filter RecordFilter) []orchd.LogRecord {
	file, err := os.Open(LogFile(dir))
	if err != nil {
		return []orchd.LogRecord{}
	}
	defer file.Close()
	var records []orchd.LogRecord
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if js.Trim(line) == "" {
			continue
		}
		var record orchd.LogRecord
		if json.Unmarshal([]byte(line), &record) != nil || !validRecord(record) || !matches(record, filter) {
			continue
		}
		records = append(records, record)
	}
	sort.SliceStable(records, func(i, j int) bool { return records[i].At < records[j].At })
	return records
}

func validRecord(r orchd.LogRecord) bool {
	return (r.Proc == orchd.LogRecordProc(types.LogProcOrchd) || r.Proc == orchd.LogRecordProc(types.LogProcCli)) && r.Level.Valid() && r.Event != ""
}

func matches(r orchd.LogRecord, f RecordFilter) bool {
	if f.Since != nil && r.At < *f.Since {
		return false
	}
	if f.Level != nil && r.Level != orchd.LogLevel(*f.Level) {
		return false
	}
	if f.Agent != nil && (r.AgentId == nil || *r.AgentId != *f.Agent) {
		return false
	}
	if f.Dispatch != nil && (r.CorrelationId == nil || *r.CorrelationId != *f.Dispatch) {
		return false
	}
	return true
}

type logger struct {
	options   types.LoggerOptions
	bound     types.LogContext
	threshold int
	pid       int
}

// CreateLogger creates a logger that appends records without interrupting the operation on a write failure.
func CreateLogger(options types.LoggerOptions, base types.LogContext) types.Logger {
	return &logger{options: options, bound: base, threshold: severity(options.Level), pid: os.Getpid()}
}

func severity(level types.LogLevel) int {
	for i, candidate := range types.LogLevels {
		if candidate == level {
			return i
		}
	}
	return -1
}
func (l *logger) SetLevel(level types.LogLevel) { l.threshold = severity(level) }
func (l *logger) Error(event string, fields map[string]types.LogValue, context *types.LogContext) {
	l.write(types.LogLevelError, event, fields, context)
}
func (l *logger) Warn(event string, fields map[string]types.LogValue, context *types.LogContext) {
	l.write(types.LogLevelWarn, event, fields, context)
}
func (l *logger) Info(event string, fields map[string]types.LogValue, context *types.LogContext) {
	l.write(types.LogLevelInfo, event, fields, context)
}
func (l *logger) Debug(event string, fields map[string]types.LogValue, context *types.LogContext) {
	l.write(types.LogLevelDebug, event, fields, context)
}
func (l *logger) Trace(event string, fields map[string]types.LogValue, context *types.LogContext) {
	l.write(types.LogLevelTrace, event, fields, context)
}
func (l *logger) ForCorrelation(id string) types.Logger {
	next := *l
	next.bound.CorrelationID = &id
	return &next
}
func (l *logger) ForAgent(id string) types.Logger { next := *l; next.bound.AgentID = &id; return &next }
func (l *logger) write(level types.LogLevel, event string, fields map[string]types.LogValue, context *types.LogContext) {
	if severity(level) > l.threshold {
		return
	}
	at := float64(time.Now().UnixMilli())
	if l.options.Now != nil {
		at = l.options.Now()
	}
	correlation, agent := l.bound.CorrelationID, l.bound.AgentID
	if context != nil {
		if context.CorrelationID != nil {
			correlation = context.CorrelationID
		}
		if context.AgentID != nil {
			agent = context.AgentID
		}
	}
	var encodedFields *map[string]*any
	if fields != nil {
		values := make(map[string]*any, len(fields))
		for key, raw := range fields {
			var value any
			if json.Unmarshal(raw, &value) == nil {
				values[key] = &value
			}
		}
		encodedFields = &values
	}
	record := orchd.LogRecord{Proc: orchd.LogRecordProc(l.options.Proc), Pid: int64(l.pid), At: at, Level: orchd.LogLevel(level), Event: event, CorrelationId: correlation, AgentId: agent, Fields: encodedFields}
	data, err := json.Marshal(record)
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(l.options.File), 0o755) != nil {
		return
	}
	file, err := os.OpenFile(l.options.File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = file.Write(append(data, '\n'))
}

// Fields turns named values into the fields a logger takes: each value as its JSON.
func Fields(fields map[string]any) map[string]types.LogValue {
	out := make(map[string]types.LogValue, len(fields))
	for name, value := range fields {
		encoded, err := json.Marshal(value)
		if err != nil {
			encoded = []byte("null")
		}
		out[name] = types.LogValue(encoded)
	}
	return out
}
