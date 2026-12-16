package claude

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/text"
)

// eventSummary is one Claude event as a line of text, cut at maxChars: the event's own text, number and boolean
// fields, then the same fields one level beneath them. The fields every event of a session repeats are left out.
func eventSummary(event *record, maxChars int) string {
	own := newRecord()
	for _, field := range event.Keys() {
		if !isEnvelopeField(field) {
			own.Set(field, event.get(field))
		}
	}
	parts := scalarFields(own, "")
	for _, field := range own.Keys() {
		if nested, ok := own.object(field); ok {
			parts = append(parts, scalarFields(nested, field+".")...)
		}
	}
	return text.Truncate(strings.Join(parts, " "), maxChars)
}

// scalarFields returns field=value for each text, number and boolean field of record, each field named under prefix.
func scalarFields(record *record, prefix string) []string {
	var fields []string
	for _, field := range record.Keys() {
		if scalar, ok := record.get(field).scalarText(); ok {
			fields = append(fields, prefix+field+"="+scalar)
		}
	}
	return fields
}
