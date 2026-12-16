package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// Kind is the JSON type of a Value.
type Kind int

// The JSON types a Value holds.
const (
	Null Kind = iota
	Bool
	Number
	String
	Array
	Object
)

// Value is one JSON value that remembers the order of an object's keys. A schema node and a value
// under validation are both Values: zod reports an object's problems in the order its schema lists
// its properties and names unknown keys in the order the input holds them, so a Go map is not enough.
// A nil *Value stands for JavaScript's undefined: a key that is absent.
type Value struct {
	Kind   Kind
	Bool   bool
	Num    float64
	Str    string
	Items  []*Value
	Keys   []string
	Fields map[string]*Value
}

// Decode reads one JSON value. An object's keys keep the order JavaScript gives them: keys that are
// array indexes first, ascending, then the others as written. A repeated key keeps its first place
// and its last value.
func Decode(data []byte) (*Value, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("schema: more than one JSON value")
	}
	return value, nil
}

func decodeValue(decoder *json.Decoder) (*Value, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch typed := token.(type) {
	case nil:
		return &Value{Kind: Null}, nil
	case bool:
		return &Value{Kind: Bool, Bool: typed}, nil
	case string:
		return &Value{Kind: String, Str: typed}, nil
	case json.Number:
		return parseNumberValue(typed)
	case json.Delim:
		if typed == '[' {
			return decodeArrayValue(decoder)
		}
		return decodeObjectValue(decoder)
	}
	return nil, fmt.Errorf("schema: unexpected token %v", token)
}

// parseNumberValue reads a JSON number token as a Number value; an out-of-range number keeps its infinity.
func parseNumberValue(number json.Number) (*Value, error) {
	parsed, err := strconv.ParseFloat(number.String(), 64)
	if err != nil && !math.IsInf(parsed, 0) {
		return nil, err
	}
	return &Value{Kind: Number, Num: parsed}, nil
}

// decodeArrayValue reads the items of an array whose opening bracket is already consumed.
func decodeArrayValue(decoder *json.Decoder) (*Value, error) {
	array := &Value{Kind: Array, Items: []*Value{}}
	for decoder.More() {
		item, err := decodeValue(decoder)
		if err != nil {
			return nil, err
		}
		array.Items = append(array.Items, item)
	}
	_, err := decoder.Token()
	return array, err
}

// decodeObjectValue reads the fields of an object whose opening brace is already consumed.
func decodeObjectValue(decoder *json.Decoder) (*Value, error) {
	object := &Value{Kind: Object, Fields: map[string]*Value{}}
	for decoder.More() {
		key, err := readObjectKey(decoder)
		if err != nil {
			return nil, err
		}
		field, err := decodeValue(decoder)
		if err != nil {
			return nil, err
		}
		if _, seen := object.Fields[key]; !seen {
			object.Keys = append(object.Keys, key)
		}
		object.Fields[key] = field
	}
	object.Keys = javascriptKeyOrder(object.Keys)
	_, err := decoder.Token()
	return object, err
}

// readObjectKey reads the next token as an object key, which must be a string.
func readObjectKey(decoder *json.Decoder) (string, error) {
	keyToken, err := decoder.Token()
	if err != nil {
		return "", err
	}
	switch held := keyToken.(type) {
	case string:
		return held, nil
	case json.Delim, bool, float64, json.Number, nil:
		return "", fmt.Errorf("schema: object key is not a string")
	}
	return "", nil
}

// javascriptKeyOrder puts keys that are array indexes first, in ascending order, and leaves the rest
// as written: the order JavaScript lists an object's own keys in.
func javascriptKeyOrder(keys []string) []string {
	var indexes []string
	var names []string
	for _, key := range keys {
		if _, ok := js.ArrayIndex(key); ok {
			indexes = append(indexes, key)
		} else {
			names = append(names, key)
		}
	}
	if len(indexes) == 0 {
		return keys
	}
	sort.SliceStable(indexes, func(i, j int) bool {
		left, _ := js.ArrayIndex(indexes[i])
		right, _ := js.ArrayIndex(indexes[j])
		return left < right
	})
	return append(indexes, names...)
}

// Get is the field named key of an object, or nil when v is not an object or has no such key.
func (v *Value) Get(key string) *Value {
	if v == nil || v.Kind != Object {
		return nil
	}
	return v.Fields[key]
}

// Text is the string a field holds, or "" when the field is absent or not a string.
func (v *Value) Text(key string) string {
	field := v.Get(key)
	if field == nil || field.Kind != String {
		return ""
	}
	return field.Str
}

// Encode writes v as compact JSON the way JavaScript's JSON.stringify does.
func Encode(v *Value) []byte {
	return EncodeIndented(v, "")
}

// EncodeIndented writes v the way JavaScript's JSON.stringify(v, null, indent) does: compact when indent
// is empty, and otherwise one item to a line, each indented by one more copy of indent per level.
func EncodeIndented(v *Value, indent string) []byte {
	var out strings.Builder
	writeValue(&out, v, indent, 0)
	return []byte(out.String())
}

// MarshalJSON writes v as Encode does, so encoding/json keeps an object's key order.
func (v *Value) MarshalJSON() ([]byte, error) {
	return Encode(v), nil
}

// UnmarshalJSON reads one JSON value into v as Decode does, so an object keeps its key order.
func (v *Value) UnmarshalJSON(data []byte) error {
	value, err := Decode(data)
	if err != nil {
		return err
	}
	*v = *value
	return nil
}

// Set puts field under key of an object, as an assignment does in JavaScript: a key already there keeps
// its place, and a new key comes last, with the array-index keys still first.
func (v *Value) Set(key string, field *Value) {
	if v.Fields == nil {
		v.Fields = map[string]*Value{}
	}
	if _, seen := v.Fields[key]; !seen {
		v.Keys = append(v.Keys, key)
	}
	v.Fields[key] = field
	v.Keys = javascriptKeyOrder(v.Keys)
}

// StringOf is what JavaScript's String(value) makes of a JSON value: a string as it is, a number as
// Number.prototype.toString prints it, an array as its items joined with commas (a null item empty), and
// an object as "[object Object]".
func StringOf(v *Value) string {
	switch v.Kind {
	case Null:
		return "null"
	case Bool:
		return strconv.FormatBool(v.Bool)
	case Number:
		return js.Number(v.Num)
	case String:
		return v.Str
	case Array:
		parts := make([]string, len(v.Items))
		for i, item := range v.Items {
			if item.Kind != Null {
				parts[i] = StringOf(item)
			}
		}
		return strings.Join(parts, ",")
	case Object:
		return "[object Object]"
	}
	return "[object Object]"
}

func writeValue(out *strings.Builder, v *Value, indent string, depth int) {
	switch v.Kind {
	case Null:
		out.WriteString("null")
	case Bool:
		out.WriteString(strconv.FormatBool(v.Bool))
	case Number:
		writeNumber(out, v.Num)
	case String:
		out.WriteString(js.Quote(v.Str))
	case Array:
		writeArrayValue(out, v, indent, depth)
	case Object:
		writeObjectValue(out, v, indent, depth)
	}
}

// writeNumber writes a finite number the way JavaScript does; NaN and infinities become null.
func writeNumber(out *strings.Builder, number float64) {
	if math.IsInf(number, 0) || math.IsNaN(number) {
		out.WriteString("null")
		return
	}
	out.WriteString(js.Number(number))
}

// writeArrayValue writes the items of an array, one to a line when indent is set.
func writeArrayValue(out *strings.Builder, v *Value, indent string, depth int) {
	if len(v.Items) == 0 {
		out.WriteString("[]")
		return
	}
	out.WriteByte('[')
	for i, item := range v.Items {
		if i > 0 {
			out.WriteByte(',')
		}
		writeLineBreak(out, indent, depth+1)
		writeValue(out, item, indent, depth+1)
	}
	writeLineBreak(out, indent, depth)
	out.WriteByte(']')
}

// writeObjectValue writes the fields of an object in key order, one to a line when indent is set.
func writeObjectValue(out *strings.Builder, v *Value, indent string, depth int) {
	if len(v.Keys) == 0 {
		out.WriteString("{}")
		return
	}
	out.WriteByte('{')
	for i, key := range v.Keys {
		if i > 0 {
			out.WriteByte(',')
		}
		writeLineBreak(out, indent, depth+1)
		out.WriteString(js.Quote(key))
		out.WriteByte(':')
		if indent != "" {
			out.WriteByte(' ')
		}
		writeValue(out, v.Fields[key], indent, depth+1)
	}
	writeLineBreak(out, indent, depth)
	out.WriteByte('}')
}

// writeLineBreak starts a new line indented to depth; compact output has no line breaks.
func writeLineBreak(out *strings.Builder, indent string, depth int) {
	if indent == "" {
		return
	}
	out.WriteByte('\n')
	out.WriteString(strings.Repeat(indent, depth))
}

// utf16Length is the length JavaScript reports for a string: its UTF-16 code units.
func utf16Length(text string) int {
	length := 0
	for _, char := range text {
		length += utf16.RuneLen(char)
	}
	return length
}
