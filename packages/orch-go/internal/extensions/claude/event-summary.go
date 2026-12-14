package claude

import (
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
)

// EventSummary is one Claude event as a line of text, cut at maxChars: the event's own text, number and boolean
// fields, then the same fields one level beneath them. The fields every event of a session repeats are left out.
// An event that is no object has no summary.
func EventSummary(event any, maxChars int) string {
	record, ok := event.(*Record)
	if !ok || record == nil {
		return ""
	}
	own := NewRecord()
	for _, field := range record.Keys() {
		if !slices.Contains(EventEnvelopeFields, field) {
			own.Set(field, record.Get(field))
		}
	}
	parts := scalarFields(own, "")
	for _, field := range own.Keys() {
		if nested, ok := own.Get(field).(*Record); ok {
			parts = append(parts, scalarFields(nested, field+".")...)
		}
	}
	return text.Truncate(strings.Join(parts, " "), maxChars)
}

// scalarFields returns field=value for each text, number and boolean field of record, each field named under prefix.
func scalarFields(record *Record, prefix string) []string {
	var fields []string
	for _, field := range record.Keys() {
		switch value := record.Get(field).(type) {
		case string:
			fields = append(fields, prefix+field+"="+value)
		case bool:
			fields = append(fields, prefix+field+"="+strconv.FormatBool(value))
		case float64:
			fields = append(fields, prefix+field+"="+schema.JSNumber(value))
		}
	}
	return fields
}
