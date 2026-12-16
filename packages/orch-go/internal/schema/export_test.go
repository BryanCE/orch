package schema

var IssuesMessage = issuesMessage

// Validate checks value against schema with the document's rules.
func (d *Document) Validate(schema *Value, value *Value) []Issue {
	return d.validate(schema, value)
}
