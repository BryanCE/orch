// Package store formats nullable database values.
package store

import "encoding/json"

// NullableJSONText returns JSON text for a value, or null when it is undefined.
func NullableJSONText(value any) string {
	text, err := json.Marshal(value)
	if err != nil {
		return "null"
	}
	return string(text)
}

// SetNonNullField adds a nullable database field only when the row contains a value.
func SetNonNullField(record map[string]any, key string, value any) {
	if value != nil {
		record[key] = value
	}
}
