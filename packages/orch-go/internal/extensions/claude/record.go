package claude

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// value is one JSON value a record holds: null, a boolean, a number, a string, a list or a record.
type value interface {
	writeJSON(b *strings.Builder)
	scalarText() (string, bool)
}

type (
	nullValue   struct{}
	boolValue   bool
	numberValue float64
	textValue   string
	listValue   []value
)

func (nullValue) writeJSON(b *strings.Builder) { b.WriteString("null") }
func (v boolValue) writeJSON(b *strings.Builder) {
	b.WriteString(strconv.FormatBool(bool(v)))
}
func (v numberValue) writeJSON(b *strings.Builder) { b.WriteString(jsonNumber(float64(v))) }
func (v textValue) writeJSON(b *strings.Builder)   { b.WriteString(js.Quote(string(v))) }
func (v listValue) writeJSON(b *strings.Builder) {
	b.WriteByte('[')
	for i, item := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		item.writeJSON(b)
	}
	b.WriteByte(']')
}

func (nullValue) scalarText() (string, bool)   { return "", false }
func (listValue) scalarText() (string, bool)   { return "", false }
func (v textValue) scalarText() (string, bool) { return string(v), true }
func (v boolValue) scalarText() (string, bool) { return strconv.FormatBool(bool(v)), true }
func (v numberValue) scalarText() (string, bool) {
	return js.Number(float64(v)), true
}

// record is a JSON object with the key order JavaScript gives an object: integer-like keys first in ascending
// order, then the other keys in the order they were set. Its JSON is what JSON.stringify writes.
type record struct {
	keys   []string
	values map[string]value
}

// newRecord returns an empty record.
func newRecord() *record {
	return &record{values: map[string]value{}}
}

// set sets key to value. A key already present keeps its place.
func (r *record) Set(key string, value value) {
	if _, ok := r.values[key]; !ok {
		r.keys = append(r.keys, key)
	}
	r.values[key] = value
}

// get returns the value under key, or nil when the key is absent.
func (r *record) get(key string) value {
	if r == nil {
		return nil
	}
	return r.values[key]
}

// Text returns the string under key, untrimmed, and whether the key holds one.
func (r *record) Text(key string) (string, bool) {
	switch value := r.get(key).(type) {
	case textValue:
		return string(value), true
	case nullValue, boolValue, numberValue, listValue, *record, nil:
		return "", false
	}
	return "", false
}

// number returns the number under key and whether the key holds one.
func (r *record) number(key string) (float64, bool) {
	switch value := r.get(key).(type) {
	case numberValue:
		return float64(value), true
	case nullValue, boolValue, listValue, textValue, *record, nil:
		return 0, false
	}
	return 0, false
}

// object returns the record under key and whether the key holds one.
func (r *record) object(key string) (*record, bool) {
	switch value := r.get(key).(type) {
	case *record:
		return value, true
	case nullValue, boolValue, numberValue, textValue, listValue, nil:
		return nil, false
	}
	return nil, false
}

// listLength is the number of items in the list under key, or zero when the key holds no list.
func (r *record) listLength(key string) int {
	return len(listOf(r.get(key)))
}

func listOf(value value) listValue {
	switch list := value.(type) {
	case listValue:
		return list
	case nullValue, boolValue, numberValue, textValue, *record, nil:
		return nil
	}
	return nil
}

// Delete removes key and its value.
func (r *record) Delete(key string) {
	if _, ok := r.values[key]; !ok {
		return
	}
	delete(r.values, key)
	r.keys = slices.DeleteFunc(r.keys, func(k string) bool { return k == key })
}

// Keys returns the keys in JavaScript's own order.
func (r *record) Keys() []string {
	if r == nil {
		return nil
	}
	var indexes, named []string
	for _, key := range r.keys {
		if _, ok := js.ArrayIndex(key); ok {
			indexes = append(indexes, key)
		} else {
			named = append(named, key)
		}
	}
	slices.SortFunc(indexes, func(a, b string) int {
		x, _ := js.ArrayIndex(a)
		y, _ := js.ArrayIndex(b)
		return cmp.Compare(x, y)
	})
	return append(indexes, named...)
}

// clone returns a shallow copy of r with its keys in the same order.
func (r *record) clone() *record {
	copied := newRecord()
	for _, key := range r.keys {
		copied.Set(key, r.values[key])
	}
	return copied
}

func (r *record) scalarText() (string, bool) { return "", false }

func (r *record) writeJSON(b *strings.Builder) {
	if r == nil {
		b.WriteString("null")
		return
	}
	b.WriteByte('{')
	for i, key := range r.Keys() {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(js.Quote(key))
		b.WriteByte(':')
		r.values[key].writeJSON(b)
	}
	b.WriteByte('}')
}

// jsonNumber is a number as JSON.stringify writes it: null for a value JSON cannot hold.
func jsonNumber(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "null"
	}
	return js.Number(value)
}

// fromSchema converts a decoded schema value to a value, an object as a record in the key order it was decoded with.
func fromSchema(value *schema.Value) value {
	switch value.Kind {
	case schema.Object:
		record := newRecord()
		for _, key := range value.Keys {
			record.Set(key, fromSchema(value.Fields[key]))
		}
		return record
	case schema.Array:
		items := make(listValue, 0, len(value.Items))
		for _, item := range value.Items {
			items = append(items, fromSchema(item))
		}
		return items
	case schema.Number:
		return numberValue(value.Num)
	case schema.String:
		return textValue(value.Str)
	case schema.Bool:
		return boolValue(value.Bool)
	case schema.Null:
		return nullValue{}
	}
	return nullValue{}
}

// JSON is r as JSON.stringify writes it.
func (r *record) JSON() []byte {
	var b strings.Builder
	r.writeJSON(&b)
	return []byte(b.String())
}

// MarshalJSON writes r as JSON.stringify would.
func (r *record) MarshalJSON() ([]byte, error) {
	return r.JSON(), nil
}

// UnmarshalJSON reads a JSON object into r.
func (r *record) UnmarshalJSON(data []byte) error {
	value, err := schema.Decode(data)
	if err != nil {
		return err
	}
	switch record := fromSchema(value).(type) {
	case *record:
		*r = *record
		return nil
	case nullValue, boolValue, numberValue, textValue, listValue, nil:
		return errors.New("claude record: not a JSON object")
	}
	return errors.New("claude record: not a JSON object")
}
