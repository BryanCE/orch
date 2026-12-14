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
	"unicode/utf8"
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
		number, err := strconv.ParseFloat(typed.String(), 64)
		if err != nil && !math.IsInf(number, 0) {
			return nil, err
		}
		return &Value{Kind: Number, Num: number}, nil
	case json.Delim:
		if typed == '[' {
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
		object := &Value{Kind: Object, Fields: map[string]*Value{}}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyToken.(string)
			if !ok {
				return nil, fmt.Errorf("schema: object key is not a string")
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
	return nil, fmt.Errorf("schema: unexpected token %v", token)
}

// javascriptKeyOrder puts keys that are array indexes first, in ascending order, and leaves the rest
// as written: the order JavaScript lists an object's own keys in.
func javascriptKeyOrder(keys []string) []string {
	var indexes []string
	var names []string
	for _, key := range keys {
		if _, ok := arrayIndex(key); ok {
			indexes = append(indexes, key)
		} else {
			names = append(names, key)
		}
	}
	if len(indexes) == 0 {
		return keys
	}
	sort.SliceStable(indexes, func(i, j int) bool {
		left, _ := arrayIndex(indexes[i])
		right, _ := arrayIndex(indexes[j])
		return left < right
	})
	return append(indexes, names...)
}

// arrayIndex reports whether key is a canonical array index: a decimal integer below 2^32-1 with no
// leading zero.
func arrayIndex(key string) (uint64, bool) {
	if key == "" || (len(key) > 1 && key[0] == '0') {
		return 0, false
	}
	index, err := strconv.ParseUint(key, 10, 64)
	if err != nil || index >= math.MaxUint32 {
		return 0, false
	}
	return index, true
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
		return javascriptNumber(v.Num)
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
	default:
		return "[object Object]"
	}
}

func writeValue(out *strings.Builder, v *Value, indent string, depth int) {
	switch v.Kind {
	case Null:
		out.WriteString("null")
	case Bool:
		out.WriteString(strconv.FormatBool(v.Bool))
	case Number:
		out.WriteString(javascriptNumber(v.Num))
	case String:
		out.WriteString(JavaScriptString(v.Str))
	case Array:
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
	case Object:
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
			out.WriteString(JavaScriptString(key))
			out.WriteByte(':')
			if indent != "" {
				out.WriteByte(' ')
			}
			writeValue(out, v.Fields[key], indent, depth+1)
		}
		writeLineBreak(out, indent, depth)
		out.WriteByte('}')
	}
}

// writeLineBreak starts a new line indented to depth; compact output has no line breaks.
func writeLineBreak(out *strings.Builder, indent string, depth int) {
	if indent == "" {
		return
	}
	out.WriteByte('\n')
	out.WriteString(strings.Repeat(indent, depth))
}

// javascriptNumber prints a number as JSON.stringify prints it: a number JSON cannot hold prints as null,
// and every other number prints as JSNumber does.
func javascriptNumber(number float64) string {
	if math.IsInf(number, 0) || math.IsNaN(number) {
		return "null"
	}
	return JSNumber(number)
}

// JSNumber prints a number as JavaScript's String gives it: NaN, Infinity or -Infinity for the values with no
// digits, zero without a sign, and an exponent only outside the range 1e-6 to 1e21 with no zero padding.
func JSNumber(value float64) string {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 1):
		return "Infinity"
	case math.IsInf(value, -1):
		return "-Infinity"
	case value == 0:
		return "0"
	}
	magnitude := math.Abs(value)
	if magnitude >= 1e-6 && magnitude < 1e21 {
		return strconv.FormatFloat(value, 'f', -1, 64)
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(value, 'e', -1, 64), "e")
	return mantissa + "e" + exponent[:1] + strings.TrimLeft(exponent[1:], "0")
}

// JavaScriptString quotes text as JSON.stringify does: it escapes the quote, the backslash and the
// control characters, and nothing else.
func JavaScriptString(text string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, char := range text {
		switch char {
		case '"':
			out.WriteString(`\"`)
		case '\\':
			out.WriteString(`\\`)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if char < 0x20 {
				fmt.Fprintf(&out, `\u%04x`, char)
			} else {
				out.WriteRune(char)
			}
		}
	}
	out.WriteByte('"')
	return out.String()
}

// utf16Length is the length JavaScript reports for a string: its UTF-16 code units.
func utf16Length(text string) int {
	length := 0
	for _, char := range text {
		length += utf16.RuneLen(char)
	}
	return length
}

// codePointLength is the number of code points in a string.
func codePointLength(text string) int {
	return utf8.RuneCountInString(text)
}

// javascriptWhitespace is every character JavaScript's String.prototype.trim removes and its \s matches.
const javascriptWhitespace = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

// javascriptTrim is text as String.prototype.trim returns it.
func javascriptTrim(text string) string {
	return strings.Trim(text, javascriptWhitespace)
}
