// Package logtest holds the loggers a test hands to code that logs.
package logtest

import (
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// record is one record a Recorder kept.
type record struct {
	Level  types.LogLevel
	Event  string
	Agent  types.AgentId
	Fields map[string]types.LogValue
}

// Recorder is a logger that keeps every record it is given.
type Recorder struct {
	state *recorderState
	agent types.AgentId
}

type recorderState struct {
	mu      sync.Mutex
	records []record
}

// NewRecorder returns a logger that keeps what it is given.
func NewRecorder() *Recorder { return &Recorder{state: &recorderState{}} }

// records returns what the recorder and the loggers made from it were given, oldest first.
func (r *Recorder) records() []record {
	r.state.mu.Lock()
	defer r.state.mu.Unlock()
	return append([]record(nil), r.state.records...)
}

// Events returns the event of each record at level, oldest first.
func (r *Recorder) Events(level types.LogLevel) []string {
	var events []string
	for _, record := range r.records() {
		if record.Level == level {
			events = append(events, record.Event)
		}
	}
	return events
}

// Last returns the newest record with the event, and false when there is none.
func (r *Recorder) Last(event string) (record, bool) {
	records := r.records()
	for index := len(records) - 1; index >= 0; index-- {
		if records[index].Event == event {
			return records[index], true
		}
	}
	return record{}, false
}

func (r *Recorder) keep(level types.LogLevel, event string, fields []types.LogField) {
	named := make(map[string]types.LogValue, len(fields))
	for _, field := range fields {
		named[field.Key] = field.Value
	}
	r.state.mu.Lock()
	defer r.state.mu.Unlock()
	r.state.records = append(r.state.records, record{Level: level, Event: event, Agent: r.agent, Fields: named})
}

func (r *Recorder) SetLevel(types.LogLevel) {}
func (r *Recorder) Error(event string, fields ...types.LogField) {
	r.keep(types.LogLevelError, event, fields)
}
func (r *Recorder) Warn(event string, fields ...types.LogField) {
	r.keep(types.LogLevelWarn, event, fields)
}
func (r *Recorder) Info(event string, fields ...types.LogField) {
	r.keep(types.LogLevelInfo, event, fields)
}
func (r *Recorder) Debug(event string, fields ...types.LogField) {
	r.keep(types.LogLevelDebug, event, fields)
}
func (r *Recorder) Trace(event string, fields ...types.LogField) {
	r.keep(types.LogLevelTrace, event, fields)
}
func (r *Recorder) ForCorrelation(types.CorrelationId) types.Logger { return r }
func (r *Recorder) ForAgent(id types.AgentId) types.Logger {
	return &Recorder{state: r.state, agent: id}
}

// Discard is a logger that drops every record.
type Discard struct{}

func (Discard) SetLevel(types.LogLevel)                         {}
func (Discard) Error(string, ...types.LogField)                 {}
func (Discard) Warn(string, ...types.LogField)                  {}
func (Discard) Info(string, ...types.LogField)                  {}
func (Discard) Debug(string, ...types.LogField)                 {}
func (Discard) Trace(string, ...types.LogField)                 {}
func (Discard) ForCorrelation(types.CorrelationId) types.Logger { return Discard{} }
func (Discard) ForAgent(types.AgentId) types.Logger             { return Discard{} }
