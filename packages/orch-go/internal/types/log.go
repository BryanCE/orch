package types

import "encoding/json"

// LogValue is what a log field holds: text, an integer, a number, a boolean, a list of text, null, or JSON already written. Only these types implement it.
type LogValue interface{ logValue() }

// LogText is a text value.
type LogText string

// LogInt is an integer value.
type LogInt int64

// LogNumber is a floating point value.
type LogNumber float64

// LogBool is a boolean value.
type LogBool bool

// LogTexts is a list of text values.
type LogTexts []string

// LogNull is the null value.
type LogNull struct{}

// LogJSON is a value already written as JSON.
type LogJSON json.RawMessage

func (LogText) logValue()   {}
func (LogInt) logValue()    {}
func (LogNumber) logValue() {}
func (LogBool) logValue()   {}
func (LogTexts) logValue()  {}
func (LogNull) logValue()   {}
func (LogJSON) logValue()   {}

// MarshalJSON writes the value as the JSON it holds.
func (value LogJSON) MarshalJSON() ([]byte, error) {
	if len(value) == 0 {
		return []byte("null"), nil
	}
	return value, nil
}

// MarshalJSON writes null.
func (LogNull) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// LogField is one named value of a log record. Build one with the constructors in internal/log.
type LogField struct {
	Key   string
	Value LogValue
}

// Logger writes structured log records. ForCorrelation and ForAgent return a logger whose records carry that id.
type Logger interface {
	SetLevel(level LogLevel)
	Error(event string, fields ...LogField)
	Warn(event string, fields ...LogField)
	Info(event string, fields ...LogField)
	Debug(event string, fields ...LogField)
	Trace(event string, fields ...LogField)
	ForCorrelation(correlationID CorrelationId) Logger
	ForAgent(agentID AgentId) Logger
}
