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

// IsLogLevel reports whether text is a declared log severity.
func IsLogLevel(text string) bool {
	return types.LogLevel(text).Valid()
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

// boundIDs are the ids a logger stamps on every record it writes.
type boundIDs struct {
	CorrelationID *string
	AgentID       *string
}

type logger struct {
	options   types.LoggerOptions
	bound     boundIDs
	threshold int
	pid       int
}

// CreateLogger creates a logger that appends records without interrupting the operation on a write failure.
func CreateLogger(options types.LoggerOptions) types.Logger {
	return &logger{options: options, threshold: severity(options.Level), pid: os.Getpid()}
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
func (l *logger) Error(event string, fields ...types.LogField) {
	l.write(types.LogLevelError, event, fields)
}
func (l *logger) Warn(event string, fields ...types.LogField) {
	l.write(types.LogLevelWarn, event, fields)
}
func (l *logger) Info(event string, fields ...types.LogField) {
	l.write(types.LogLevelInfo, event, fields)
}
func (l *logger) Debug(event string, fields ...types.LogField) {
	l.write(types.LogLevelDebug, event, fields)
}
func (l *logger) Trace(event string, fields ...types.LogField) {
	l.write(types.LogLevelTrace, event, fields)
}
func (l *logger) ForCorrelation(id string) types.Logger {
	next := *l
	next.bound.CorrelationID = &id
	return &next
}
func (l *logger) ForAgent(id string) types.Logger { next := *l; next.bound.AgentID = &id; return &next }
func (l *logger) write(level types.LogLevel, event string, fields []types.LogField) {
	if severity(level) > l.threshold {
		return
	}
	at := float64(time.Now().UnixMilli())
	if l.options.Now != nil {
		at = l.options.Now()
	}
	var encodedFields *map[string]*any
	if len(fields) != 0 {
		values := make(map[string]*any, len(fields))
		for _, field := range fields {
			var value any = field.Value
			values[field.Key] = &value
		}
		encodedFields = &values
	}
	record := orchd.LogRecord{Proc: orchd.LogRecordProc(l.options.Proc), Pid: int64(l.pid), At: at, Level: orchd.LogLevel(level), Event: event, CorrelationId: l.bound.CorrelationID, AgentId: l.bound.AgentID, Fields: encodedFields}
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

// Text is a text field.
func Text(key, text string) types.LogField {
	return types.LogField{Key: key, Value: types.LogText(text)}
}

// TextOrNull is a text field that logs null when text is nil.
func TextOrNull(key string, text *string) types.LogField {
	if text == nil {
		return types.LogField{Key: key, Value: types.LogNull{}}
	}
	return Text(key, *text)
}

// Int is an integer field.
func Int(key string, number int64) types.LogField {
	return types.LogField{Key: key, Value: types.LogInt(number)}
}

// Number is a floating point field.
func Number(key string, number float64) types.LogField {
	return types.LogField{Key: key, Value: types.LogNumber(number)}
}

// Bool is a boolean field.
func Bool(key string, flag bool) types.LogField {
	return types.LogField{Key: key, Value: types.LogBool(flag)}
}

// Texts is a field that holds a list of text.
func Texts(key string, texts []string) types.LogField {
	return types.LogField{Key: key, Value: types.LogTexts(texts)}
}

// Err is the field "error" holding an error's message, or null for no error.
func Err(err error) types.LogField {
	if err == nil {
		return types.LogField{Key: "error", Value: types.LogNull{}}
	}
	return Text("error", err.Error())
}

// JSON is a field that holds a value already written as JSON.
func JSON(key string, raw json.RawMessage) types.LogField {
	return types.LogField{Key: key, Value: types.LogJSON(raw)}
}

// Null is a field that logs null.
func Null(key string) types.LogField { return types.LogField{Key: key, Value: types.LogNull{}} }

// IntOrNull is an integer field that logs null when number is nil.
func IntOrNull(key string, number *int64) types.LogField {
	if number == nil {
		return Null(key)
	}
	return Int(key, *number)
}
