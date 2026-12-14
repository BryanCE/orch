package claude

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// Record is a JSON object with the key order JavaScript gives an object: integer-like keys first in ascending
// order, then the other keys in the order they were set. Stringify writes it the way JSON.stringify does.
type Record struct {
	keys   []string
	values map[string]any
}

// NewRecord returns an empty Record.
func NewRecord() *Record {
	return &Record{values: map[string]any{}}
}

// Set sets key to value. A key already present keeps its place.
func (r *Record) Set(key string, value any) {
	if _, ok := r.values[key]; !ok {
		r.keys = append(r.keys, key)
	}
	r.values[key] = value
}

// Get returns the value under key, or nil when the key is absent or its value is null.
func (r *Record) Get(key string) any {
	if r == nil {
		return nil
	}
	return r.values[key]
}

// Delete removes key and its value.
func (r *Record) Delete(key string) {
	if _, ok := r.values[key]; !ok {
		return
	}
	delete(r.values, key)
	r.keys = slices.DeleteFunc(r.keys, func(k string) bool { return k == key })
}

// Keys returns the keys in JavaScript's own order.
func (r *Record) Keys() []string {
	var indexes, named []string
	for _, key := range r.keys {
		if _, ok := arrayIndex(key); ok {
			indexes = append(indexes, key)
		} else {
			named = append(named, key)
		}
	}
	slices.SortFunc(indexes, func(a, b string) int {
		x, _ := arrayIndex(a)
		y, _ := arrayIndex(b)
		return cmp.Compare(x, y)
	})
	return append(indexes, named...)
}

// Clone returns a shallow copy of r with its keys in the same order.
func (r *Record) Clone() *Record {
	copied := NewRecord()
	for _, key := range r.keys {
		copied.Set(key, r.values[key])
	}
	return copied
}

// Spread is the object literal {...parts}: every part's keys in order, a later part's value replacing an
// earlier one under the same key.
func Spread(parts ...*Record) *Record {
	merged := NewRecord()
	for _, part := range parts {
		if part == nil {
			continue
		}
		for _, key := range part.Keys() {
			merged.Set(key, part.values[key])
		}
	}
	return merged
}

// arrayIndex reports whether key is a canonical array index, the keys JavaScript orders first.
func arrayIndex(key string) (uint32, bool) {
	number, err := strconv.ParseUint(key, 10, 32)
	if err != nil || number == math.MaxUint32 || strconv.FormatUint(number, 10) != key {
		return 0, false
	}
	return uint32(number), true
}

// Stringify is JSON.stringify of a value this package builds or parses: nil, a boolean, a string, a number,
// a []any or a *Record. Any other type is an error.
func Stringify(value any) (string, error) {
	var b strings.Builder
	if err := writeJSON(&b, value); err != nil {
		return "", err
	}
	return b.String(), nil
}

// writeJSON writes value as JSON.stringify would.
func writeJSON(b *strings.Builder, value any) error {
	switch v := value.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case string:
		b.WriteString(schema.JavaScriptString(v))
	case float64:
		b.WriteString(jsonNumber(v))
	case int:
		b.WriteString(strconv.Itoa(v))
	case int64:
		b.WriteString(strconv.FormatInt(v, 10))
	case []any:
		b.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeJSON(b, item); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case *Record:
		if v == nil {
			b.WriteString("null")
			return nil
		}
		b.WriteByte('{')
		for i, key := range v.Keys() {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(schema.JavaScriptString(key))
			b.WriteByte(':')
			if err := writeJSON(b, v.values[key]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return fmt.Errorf("claude record: %T is not a JSON value", value)
	}
	return nil
}

// jsonNumber is a number as JSON.stringify writes it: null for a value JSON cannot hold.
func jsonNumber(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "null"
	}
	return schema.JSNumber(value)
}

// fromValue converts a decoded schema value to the Go values a Record holds: an object as a *Record in the key
// order it was decoded with, an array as []any, a number as float64, and a string, a boolean or nil as itself.
func fromValue(value *schema.Value) any {
	switch value.Kind {
	case schema.Object:
		record := NewRecord()
		for _, key := range value.Keys {
			record.Set(key, fromValue(value.Fields[key]))
		}
		return record
	case schema.Array:
		items := make([]any, 0, len(value.Items))
		for _, item := range value.Items {
			items = append(items, fromValue(item))
		}
		return items
	case schema.Number:
		return value.Num
	case schema.String:
		return value.Str
	case schema.Bool:
		return value.Bool
	}
	return nil
}

// MarshalJSON writes r as JSON.stringify would.
func (r *Record) MarshalJSON() ([]byte, error) {
	text, err := Stringify(r)
	return []byte(text), err
}

// UnmarshalJSON reads a JSON object into r.
func (r *Record) UnmarshalJSON(data []byte) error {
	value, err := schema.Decode(data)
	if err != nil {
		return err
	}
	record, ok := fromValue(value).(*Record)
	if !ok {
		return errors.New("claude record: not a JSON object")
	}
	*r = *record
	return nil
}
