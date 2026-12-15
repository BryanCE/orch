package json

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// pathStep is one key or index in a JSON value path.
type pathStep interface {
	isPathStep()
}

// key selects a key in a JSON object.
type key string

func (key) isPathStep() {}

// index selects an element in a JSON list.
type index int

func (index) isPathStep() {}

// JsonValueFrom encodes a typed value as a generated JSON value tree.
func JsonValueFrom[T any](value T) (orchd.JsonValue, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return orchd.JsonValue{}, err
	}
	var result orchd.JsonValue
	if err := json.Unmarshal(raw, &result); err != nil {
		return orchd.JsonValue{}, err
	}
	return result, nil
}

// JsonValueKind is the first byte of a JSON value, or zero if it is not valid JSON.
func JsonValueKind(value orchd.JsonValue) byte {
	raw, err := value.MarshalJSON()
	if err != nil || !json.Valid(raw) {
		return 0
	}
	return Kind(raw)
}

// JsonValueText returns a JSON string value and whether it has that shape.
func JsonValueText(value orchd.JsonValue) (string, bool) {
	if JsonValueKind(value) != '"' {
		return "", false
	}
	text, err := value.AsJsonValue3()
	return text, err == nil
}

// jsonValueList returns a JSON list value and whether it has that shape.
func jsonValueList(value orchd.JsonValue) ([]*orchd.JsonValue, bool) {
	if JsonValueKind(value) != '[' {
		return nil, false
	}
	list, err := value.AsJsonValue4()
	return list, err == nil
}

// jsonValueRecord returns a JSON object value and whether it has that shape.
func jsonValueRecord(value orchd.JsonValue) (map[string]*orchd.JsonValue, bool) {
	if JsonValueKind(value) != '{' {
		return nil, false
	}
	record, err := value.AsJsonValue5()
	return record, err == nil
}

// isJsonValue reports whether value is valid JSON of any shape.
func isJsonValue(value orchd.JsonValue) bool {
	raw, err := value.MarshalJSON()
	return err == nil && json.Valid(raw)
}

// valueAt returns the value at path, and false when a step has no value or the shape does not match.
func valueAt(root orchd.JsonValue, path ...pathStep) (orchd.JsonValue, bool) {
	current := root
	for _, step := range path {
		switch part := step.(type) {
		case key:
			record, ok := jsonValueRecord(current)
			if !ok {
				return orchd.JsonValue{}, false
			}
			value, exists := record[string(part)]
			if !exists || value == nil {
				return orchd.JsonValue{}, false
			}
			current = *value
		case index:
			list, ok := jsonValueList(current)
			if !ok || part < 0 || int(part) >= len(list) || list[int(part)] == nil {
				return orchd.JsonValue{}, false
			}
			current = *list[int(part)]
		}
	}
	return current, true
}
