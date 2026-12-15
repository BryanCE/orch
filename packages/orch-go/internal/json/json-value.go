package json

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// PathStep is one key or index in a JSON value path.
type PathStep interface {
	pathStep()
}

// Key selects a key in a JSON object.
type Key string

func (Key) pathStep() {}

// Index selects an element in a JSON list.
type Index int

func (Index) pathStep() {}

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

// JsonValueNumber returns a JSON number value and whether it has that shape.
func JsonValueNumber(value orchd.JsonValue) (float64, bool) {
	kind := JsonValueKind(value)
	if kind != '-' && (kind < '0' || kind > '9') {
		return 0, false
	}
	number, err := value.AsJsonValue2()
	return number, err == nil
}

// JsonValueBool returns a JSON boolean value and whether it has that shape.
func JsonValueBool(value orchd.JsonValue) (bool, bool) {
	kind := JsonValueKind(value)
	if kind != 't' && kind != 'f' {
		return false, false
	}
	boolean, err := value.AsJsonValue1()
	return boolean, err == nil
}

// JsonValueList returns a JSON list value and whether it has that shape.
func JsonValueList(value orchd.JsonValue) ([]*orchd.JsonValue, bool) {
	if JsonValueKind(value) != '[' {
		return nil, false
	}
	list, err := value.AsJsonValue4()
	return list, err == nil
}

// JsonValueRecord returns a JSON object value and whether it has that shape.
func JsonValueRecord(value orchd.JsonValue) (map[string]*orchd.JsonValue, bool) {
	if JsonValueKind(value) != '{' {
		return nil, false
	}
	record, err := value.AsJsonValue5()
	return record, err == nil
}

// IsJsonValue reports whether value is valid JSON of any shape.
func IsJsonValue(value orchd.JsonValue) bool {
	raw, err := value.MarshalJSON()
	return err == nil && json.Valid(raw)
}

// ValueAt returns the value at path, and false when a step has no value or the shape does not match.
func ValueAt(root orchd.JsonValue, path ...PathStep) (orchd.JsonValue, bool) {
	current := root
	for _, step := range path {
		switch part := step.(type) {
		case Key:
			record, ok := JsonValueRecord(current)
			if !ok {
				return orchd.JsonValue{}, false
			}
			value, exists := record[string(part)]
			if !exists || value == nil {
				return orchd.JsonValue{}, false
			}
			current = *value
		case Index:
			list, ok := JsonValueList(current)
			if !ok || part < 0 || int(part) >= len(list) || list[int(part)] == nil {
				return orchd.JsonValue{}, false
			}
			current = *list[int(part)]
		}
	}
	return current, true
}
