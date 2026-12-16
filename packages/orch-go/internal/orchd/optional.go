package orchd

import "encoding/json"

// Scalar is what an Optional holds: a value type whose zero value is a value of its own.
type Scalar interface {
	~bool | ~int | ~int64 | ~float64 | ~string
}

// Optional is a value that can be absent, for a T whose zero value is a value of its own: a number,
// a bool, or a string where the empty string is legal. A field of it takes the tag omitzero; an
// absent one is the zero value, so the tag leaves it out of an encoding; without the tag it is written as null.
type Optional[T Scalar] struct {
	Value T
	Set   bool
}

// Some is the optional that holds value.
func Some[T Scalar](value T) Optional[T] { return Optional[T]{Value: value, Set: true} }

// Maybe is the optional of a (value, ok) answer: value when ok, else absent.
func Maybe[T Scalar](value T, ok bool) Optional[T] {
	if !ok {
		return Optional[T]{}
	}
	return Some(value)
}

// NonEmpty is text whose empty value means absent, as an optional: written as null when it is empty.
func NonEmpty(text string) Optional[string] { return Maybe(text, text != "") }

// Else is the optional itself, or the fallback as a present value when the optional is absent.
func (o Optional[T]) Else(fallback T) Optional[T] {
	if o.Set {
		return o
	}
	return Optional[T]{Value: fallback, Set: true}
}

// MarshalJSON writes the held value, or null when the optional is absent.
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.Set {
		return []byte("null"), nil
	}
	return json.Marshal(o.Value)
}

// UnmarshalJSON reads null as absent and any other value as held.
func (o *Optional[T]) UnmarshalJSON(body []byte) error {
	if string(body) == "null" {
		*o = Optional[T]{}
		return nil
	}
	var value T
	if err := json.Unmarshal(body, &value); err != nil {
		return err
	}
	*o = Some(value)
	return nil
}
