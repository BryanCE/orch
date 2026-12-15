// Package json contains value guards for JSON-shaped data and the one JSON.stringify every Go module
// writes JSON through.
package json

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// Kind is the first byte of a JSON value: '"' a string, '[' a list, '{' an object, 't' or 'f' a boolean, 'n' null, a digit or '-' a number, and 0 for no text.
func Kind(raw []byte) byte {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return 0
	}
	return trimmed[0]
}

// Reshape is value read back as T through its JSON form: a struct as the map its fields encode to, a map
// as the struct it decodes into, one generated type as another of the same shape. Every conversion that
// goes through JSON goes through it.
func Reshape[T, S any](value S) (T, error) {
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

// encode is JSON.stringify: <, > and & are left as they are, U+2028 and U+2029 are written as the characters
// themselves, and there is no trailing newline.
func encode[T any](value T, prefix string, indent string) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if indent != "" {
		encoder.SetIndent(prefix, indent)
	}
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return unescapeLineSeparators(string(bytes.TrimSuffix(buffer.Bytes(), []byte("\n")))), nil
}

// unescapeLineSeparators replaces the escapes encoding/json writes for U+2028 and U+2029 with the characters,
// which JSON.stringify leaves unescaped. An escaped backslash is copied as a pair, so the text after it is never
// read as the start of an escape.
func unescapeLineSeparators(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' {
			out.WriteByte(text[i])
			continue
		}
		if strings.HasPrefix(text[i:], `\u2028`) {
			out.WriteString("\u2028")
			i += len(`\u2028`) - 1
			continue
		}
		if strings.HasPrefix(text[i:], `\u2029`) {
			out.WriteString("\u2029")
			i += len(`\u2029`) - 1
			continue
		}
		out.WriteByte('\\')
		if i+1 < len(text) {
			out.WriteByte(text[i+1])
			i++
		}
	}
	return out.String()
}

// OrderedField is one key of a JSON object and the value it holds.
type OrderedField[T any] struct {
	Key   string
	Value T
}

// OrderedObject is a JSON object whose keys are written in the order they are listed.
type OrderedObject[T any] []OrderedField[T]

// MarshalJSON writes the object with its keys in the order they are listed.
func (object OrderedObject[T]) MarshalJSON() ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteByte('{')
	for index, field := range object {
		if index > 0 {
			buffer.WriteByte(',')
		}
		value, err := Stringify(field.Value, false)
		if err != nil {
			return nil, err
		}
		buffer.WriteString(Quote(field.Key) + ":" + value)
	}
	buffer.WriteByte('}')
	return buffer.Bytes(), nil
}

// Stringify is JSON.stringify(value), or JSON.stringify(value, null, 2) when indent is set.
func Stringify[T any](value T, indent bool) (string, error) {
	if indent {
		return encode(value, "", "  ")
	}
	return encode(value, "", "")
}

// Text is Stringify, with "null" for a value that will not encode.
func Text[T any](value T, indent bool) string {
	text, err := Stringify(value, indent)
	if err != nil {
		return "null"
	}
	return text
}

// TextIndent is JSON.stringify(value, null, 2) with every line after the first carrying prefix, and
// "null" for a value that will not encode.
func TextIndent[T any](value T, prefix string) string {
	text, err := encode(value, prefix, "  ")
	if err != nil {
		return "null"
	}
	return text
}

// Quote is JSON.stringify(text) for a string, as js.Quote writes it.
func Quote(text string) string {
	return js.Quote(text)
}
