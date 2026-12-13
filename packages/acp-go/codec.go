package acp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
)

// This file holds the helpers the generated codecs and the hand-written union
// codecs share. Nothing here is exported.

// decodeValue decodes one JSON value into a T.
func decodeValue[T any](data []byte) (T, error) {
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		var zero T
		return zero, err
	}
	return value, nil
}

// encodeValue encodes one T with the standard encoder.
func encodeValue[T any](value T) ([]byte, error) { return json.Marshal(value) }

// decodeSliceOf returns a decoder for a JSON array whose items dec decodes. With
// skipInvalid set, an item that fails to decode is dropped and the rest are
// kept, which is the schema's skip-invalid-items rule.
func decodeSliceOf[E any](dec func([]byte) (E, error), skipInvalid bool) func([]byte) ([]E, error) {
	return func(data []byte) ([]E, error) {
		var items []json.RawMessage
		if err := json.Unmarshal(data, &items); err != nil {
			return nil, err
		}
		out := make([]E, 0, len(items))
		for i, item := range items {
			value, err := dec(item)
			if err != nil {
				if skipInvalid {
					continue
				}
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			out = append(out, value)
		}
		return out, nil
	}
}

// decodeMapOf returns a decoder for a JSON object whose values dec decodes.
func decodeMapOf[E any](dec func([]byte) (E, error)) func([]byte) (map[string]E, error) {
	return func(data []byte) (map[string]E, error) {
		var items map[string]json.RawMessage
		if err := json.Unmarshal(data, &items); err != nil {
			return nil, err
		}
		out := make(map[string]E, len(items))
		for key, item := range items {
			value, err := dec(item)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key, err)
			}
			out[key] = value
		}
		return out, nil
	}
}

// encodeSliceOf returns an encoder for a JSON array whose items enc encodes. A
// nil slice encodes as an empty array.
func encodeSliceOf[E any](enc func(E) ([]byte, error)) func([]E) ([]byte, error) {
	return func(items []E) ([]byte, error) {
		var buf bytes.Buffer
		buf.WriteByte('[')
		for i, item := range items {
			if i > 0 {
				buf.WriteByte(',')
			}
			encoded, err := enc(item)
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			buf.Write(encoded)
		}
		buf.WriteByte(']')
		return buf.Bytes(), nil
	}
}

// encodeMapOf returns an encoder for a JSON object whose values enc encodes. Keys
// are written in sorted order.
func encodeMapOf[E any](enc func(E) ([]byte, error)) func(map[string]E) ([]byte, error) {
	return func(items map[string]E) ([]byte, error) {
		keys := make([]string, 0, len(items))
		for key := range items {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		w := newObjWriter()
		for _, key := range keys {
			putField(w, key, items[key], enc)
		}
		return w.finish()
	}
}

// codecIsNull reports whether raw is the JSON literal null.
func codecIsNull(raw []byte) bool { return string(bytes.TrimSpace(raw)) == "null" }

// isZeroValue reports whether value is the zero value of its type.
func isZeroValue[T any](value T) bool { return reflect.ValueOf(&value).Elem().IsZero() }

// codecObject splits a JSON object into its members. A JSON null yields a nil
// map and no error; any other non-object is an error.
func codecObject(data []byte) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// objWriter builds a JSON object member by member, keeping the first error.
type objWriter struct {
	buf  bytes.Buffer
	seen map[string]bool
	err  error
}

func newObjWriter() *objWriter {
	w := &objWriter{seen: map[string]bool{}}
	w.buf.WriteByte('{')
	return w
}

// put appends one member whose value is already encoded.
func (w *objWriter) put(key string, encoded []byte) {
	if w.err != nil {
		return
	}
	if !json.Valid(encoded) {
		w.err = fmt.Errorf("%s: invalid JSON value", key)
		return
	}
	if len(w.seen) > 0 {
		w.buf.WriteByte(',')
	}
	w.seen[key] = true
	name, _ := json.Marshal(key)
	w.buf.Write(name)
	w.buf.WriteByte(':')
	w.buf.Write(encoded)
}

// fail records an error unless one is already recorded.
func (w *objWriter) fail(key string, err error) {
	if w.err == nil && err != nil {
		w.err = fmt.Errorf("%s: %w", key, err)
	}
}

// merge appends every member of the JSON object obj that is not written yet, in
// sorted key order.
func (w *objWriter) merge(obj []byte) {
	if w.err != nil {
		return
	}
	fields, err := codecObject(obj)
	if err != nil {
		w.err = err
		return
	}
	w.mergeFields(fields)
}

// mergeFields appends every member of fields that is not written yet, in sorted
// key order.
func (w *objWriter) mergeFields(fields map[string]json.RawMessage) {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !w.seen[key] {
			w.put(key, fields[key])
		}
	}
}

// extra appends the members of e that the schema does not define.
func (w *objWriter) extra(e Extra) { w.mergeFields(e) }

// finish closes the object and returns it.
func (w *objWriter) finish() ([]byte, error) {
	if w.err != nil {
		return nil, w.err
	}
	w.buf.WriteByte('}')
	return w.buf.Bytes(), nil
}

// putField encodes value with enc and appends it under key.
func putField[T any](w *objWriter, key string, value T, enc func(T) ([]byte, error)) {
	if w.err != nil {
		return
	}
	encoded, err := enc(value)
	if err != nil {
		w.fail(key, err)
		return
	}
	w.put(key, encoded)
}

// errNilUnion is the error an encoder returns for a nil union value.
func errNilUnion(name string) error { return errors.New("acp: nil " + name) }
