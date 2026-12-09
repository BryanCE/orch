// Package protocol is orch's RPC protocol in Go: the types in rpc_gen.go are generated from
// packages/orch/protocol/rpc.schema.json, which zod writes from protocol.ts. This file holds the
// few generic types and helpers the generated code is written against.
package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// Error returns the RPC error's code and message.
func (e *RPCError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// Null is a value that is always null.
type Null struct{}

func (Null) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

func (*Null) UnmarshalJSON(data []byte) error { return expectLiteral(data, "null") }

// NoParams is the params of a method that takes none: the request carries no params key.
type NoParams struct{}

// List is a JSON array. A nil List marshals as [], since every list on the wire is a list,
// never null; a field that may be null is a *List.
type List[T any] []T

func (l List[T]) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]T(l))
}

// Map is a JSON object keyed by string. A nil Map marshals as {}.
type Map[V any] map[string]V

func (m Map[V]) MarshalJSON() ([]byte, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(map[string]V(m))
}

type nullishState uint8

const (
	nullishAbsent nullishState = iota
	nullishNull
	nullishValue
)

// Nullish is a field that may be absent, null, or a value, and the three mean different things:
// in a status patch, absent leaves a field as it is and null clears it.
type Nullish[T any] struct {
	state nullishState
	value T
}

// Absent is a Nullish field left out.
func Absent[T any]() Nullish[T] { return Nullish[T]{} }

// Cleared is a Nullish field sent as null.
func Cleared[T any]() Nullish[T] { return Nullish[T]{state: nullishNull} }

// Present is a Nullish field holding value.
func Present[T any](value T) Nullish[T] { return Nullish[T]{state: nullishValue, value: value} }

// IsZero says the field is absent, so omitzero leaves it out.
func (n Nullish[T]) IsZero() bool { return n.state == nullishAbsent }

// IsNull says the field was sent as null.
func (n Nullish[T]) IsNull() bool { return n.state == nullishNull }

// Get returns the value and whether there is one.
func (n Nullish[T]) Get() (T, bool) { return n.value, n.state == nullishValue }

func (n Nullish[T]) MarshalJSON() ([]byte, error) {
	if n.state != nullishValue {
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

func (n *Nullish[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*n = Cleared[T]()
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*n = Present(value)
	return nil
}

// expectLiteral checks that data is the one JSON value a literal type admits.
func expectLiteral(data []byte, want string) error {
	var got, expected any
	if err := json.Unmarshal(data, &got); err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		return err
	}
	if got != expected {
		return fmt.Errorf("want %s, got %s", want, bytes.TrimSpace(data))
	}
	return nil
}

// enum is a string type that lists its values.
type enum[E any] interface {
	~string
	Values() []E
}

// unmarshalEnum reads a string and refuses one the enum does not list.
func unmarshalEnum[E enum[E]](data []byte, target *E) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	value := E(text)
	if !slices.Contains(value.Values(), value) {
		return fmt.Errorf("%q is not one of %v", text, value.Values())
	}
	*target = value
	return nil
}

// marshalWithExtra marshals known, an object, with the keys in extra added.
func marshalWithExtra(known any, extra map[string]json.RawMessage) ([]byte, error) {
	data, err := json.Marshal(known)
	if err != nil || len(extra) == 0 {
		return data, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	for key, value := range extra {
		if _, named := fields[key]; !named {
			fields[key] = value
		}
	}
	return json.Marshal(fields)
}

// unmarshalWithExtra reads data into known and returns the keys known does not name.
func unmarshalWithExtra(data []byte, known any, names ...string) (map[string]json.RawMessage, error) {
	if err := json.Unmarshal(data, known); err != nil {
		return nil, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	for _, name := range names {
		delete(fields, name)
	}
	if len(fields) == 0 {
		return nil, nil
	}
	return fields, nil
}

// readTag reads the string under key, the property that says which shape a union holds.
func readTag(data []byte, key string) (string, error) {
	fields, err := readKeys(data)
	if err != nil {
		return "", err
	}
	raw, ok := fields[key]
	if !ok {
		return "", fmt.Errorf("no %s", key)
	}
	var tag string
	if err := json.Unmarshal(raw, &tag); err != nil {
		return "", fmt.Errorf("%s is not a string", key)
	}
	return tag, nil
}

// readKeys reads an object's keys and their raw values.
func readKeys(data []byte) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// hasKeys says whether every key is present.
func hasKeys(fields map[string]json.RawMessage, keys ...string) bool {
	for _, key := range keys {
		if _, ok := fields[key]; !ok {
			return false
		}
	}
	return true
}
