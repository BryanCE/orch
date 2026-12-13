// Package json contains value guards for JSON-shaped data.
package json

// IsRecord reports whether value is a non-null object and not an array.
func IsRecord(value any) bool {
	_, ok := value.(map[string]any)
	return ok
}
