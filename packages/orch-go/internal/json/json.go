// Package json contains value guards for JSON-shaped data and the one JSON.stringify every Go module
// writes JSON through.
package json

import (
	"bytes"
	"encoding/json"
)

// IsRecord reports whether value is a non-null object and not an array.
func IsRecord(value any) bool {
	_, ok := value.(map[string]any)
	return ok
}

// Reshape is value read back as T through its JSON form: a struct as the map its fields encode to, a map
// as the struct it decodes into, one generated type as another of the same shape. Every conversion that
// goes through JSON goes through it.
func Reshape[T any](value any) (T, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		var zero T
		return zero, err
	}
	return Decode[T](encoded)
}

// Decode is data read as a T.
func Decode[T any](data []byte) (T, error) {
	var value T
	err := json.Unmarshal(data, &value)
	return value, err
}

// encode is JSON.stringify: <, > and & are left as they are, and there is no trailing newline.
func encode(value any, prefix string, indent string) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if indent != "" {
		encoder.SetIndent(prefix, indent)
	}
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return string(bytes.TrimSuffix(buffer.Bytes(), []byte("\n"))), nil
}

// Stringify is JSON.stringify(value), or JSON.stringify(value, null, 2) when indent is set.
func Stringify(value any, indent bool) (string, error) {
	if indent {
		return encode(value, "", "  ")
	}
	return encode(value, "", "")
}

// Text is Stringify, with "null" for a value that will not encode.
func Text(value any, indent bool) string {
	text, err := Stringify(value, indent)
	if err != nil {
		return "null"
	}
	return text
}

// TextIndent is JSON.stringify(value, null, 2) with every line after the first carrying prefix, and
// "null" for a value that will not encode.
func TextIndent(value any, prefix string) string {
	text, err := encode(value, prefix, "  ")
	if err != nil {
		return "null"
	}
	return text
}

// Quote is JSON.stringify(text): the string quoted. A string always encodes.
func Quote(text string) string {
	return Text(text, false)
}
