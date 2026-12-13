// Package shapes validates protocol shapes.
package shapes

import "math"

// IsJsonValue reports whether value is null, a boolean, a number, a string, a list of JSON values, or an object of them.
func IsJsonValue(value any) bool {
	switch item := value.(type) {
	case nil, bool, string, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	case float64:
		return !math.IsNaN(item) && !math.IsInf(item, 0)
	case float32:
		return !math.IsNaN(float64(item)) && !math.IsInf(float64(item), 0)
	case []any:
		for _, child := range item {
			if !IsJsonValue(child) {
				return false
			}
		}
		return true
	case map[string]any:
		for _, child := range item {
			if !IsJsonValue(child) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
