// Package store formats nullable database values.
package store

import "encoding/json"

// nullableJSONText returns JSON text for a value, or nil (SQL NULL) when the value is undefined, which is a nil
// value here. A value that cannot be encoded is an error.
func nullableJSONText[T any](value *T) (*string, error) {
	if value == nil {
		return nil, nil
	}
	text, err := json.Marshal(*value)
	if err != nil {
		return nil, err
	}
	encoded := string(text)
	return &encoded, nil
}

// SetNonNullField adds a nullable database field only when the row contains a value.
func SetNonNullField(record map[string]any, key string, value any) {
	if value != nil {
		record[key] = value
	}
}
