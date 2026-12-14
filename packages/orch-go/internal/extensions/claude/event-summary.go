package claude

import (
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/text"
)

// EventSummary is one Claude event as a line of text, cut at maxChars: the event's own text, number and boolean
// fields, then the same fields one level beneath them. The fields every event of a session repeats are left out.
func EventSummary(event *Record, maxChars int) string {
	own := newRecord()
	for _, field := range event.Keys() {
		if !slices.Contains(eventEnvelopeFields(), field) {
			own.Set(field, event.Get(field))
		}
	}
	parts := scalarFields(own, "")
	for _, field := range own.Keys() {
		if nested, ok := own.Object(field); ok {
			parts = append(parts, scalarFields(nested, field+".")...)
		}
	}
	return text.Truncate(strings.Join(parts, " "), maxChars)
}

// scalarFields returns field=value for each text, number and boolean field of record, each field named under prefix.
func scalarFields(record *Record, prefix string) []string {
	var fields []string
	for _, field := range record.Keys() {
		if scalar, ok := record.Get(field).scalarText(); ok {
			fields = append(fields, prefix+field+"="+scalar)
		}
	}
	return fields
}
