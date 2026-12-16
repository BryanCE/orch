package orchd

import (
	"bytes"
	"encoding/json"
)

// Patch is a field a writer may leave out, reset to null, or set. The zero value is left out.
type Patch[T any] struct {
	state patchState
	value T
}

// patchState is what a Patch holds for its field.
type patchState int

const (
	// patchKept is a field the writer left out. It is the zero value, so a Patch is left out by default.
	patchKept patchState = iota
	// patchReset is a field the writer set to null.
	patchReset
	// patchSet is a field the writer set to a value.
	patchSet
)

// PatchKeep is a Patch that leaves the field as it was.
func PatchKeep[T any]() Patch[T] {
	return Patch[T]{state: patchKept}
}

// PatchReset is a Patch that sets the field to null.
func PatchReset[T any]() Patch[T] {
	return Patch[T]{state: patchReset}
}

// PatchSet is a Patch that sets the field to value.
func PatchSet[T any](value T) Patch[T] {
	return Patch[T]{state: patchSet, value: value}
}

// PatchSetOrKeep is a Patch that sets the field to the value value points to, and leaves the field as it
// was when value is nil.
func PatchSetOrKeep[T any](value *T) Patch[T] {
	if value == nil {
		return PatchKeep[T]()
	}
	return PatchSet(*value)
}

// Patched is the optional after the patch: itself when the patch leaves the field out, absent when the
// patch resets the field, and the patch's value when it sets the field.
func (o Optional[T]) Patched(p Patch[T]) Optional[T] {
	value, set := p.Value()
	if set {
		return Some(value)
	}
	if p.IsReset() {
		return Optional[T]{}
	}
	return o
}

// Value is the value of a set field, and true. It is the zero value and false when the patch leaves
// the field out or resets it.
func (p Patch[T]) Value() (value T, set bool) {
	if p.state != patchSet {
		return value, false
	}
	return p.value, true
}

// IsReset says whether the patch resets the field to null.
func (p Patch[T]) IsReset() bool {
	return p.state == patchReset
}

// IsZero says whether the patch leaves the field out. encoding/json reads it for the omitzero tag.
func (p Patch[T]) IsZero() bool {
	return p.state == patchKept
}

// MarshalJSON writes a set field as its value and a reset field as null. A kept field has no value to
// write, so it is written as null too; the omitzero tag keeps it out of a struct's encoding.
func (p Patch[T]) MarshalJSON() ([]byte, error) {
	value, set := p.Value()
	if !set {
		return []byte("null"), nil
	}
	return json.Marshal(value)
}

// UnmarshalJSON reads null as a reset field and any other JSON as a set field. A key the document
// leaves out never reaches UnmarshalJSON, so the field stays as it was.
func (p *Patch[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*p = PatchReset[T]()
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*p = PatchSet(value)
	return nil
}

// PatchPart is Patched for a column that holds one part of the patched value: kept gives previous,
// reset gives absent, and set gives that part of the new value.
func PatchPart[T any, U Scalar](p Patch[T], previous Optional[U], part func(T) U) Optional[U] {
	value, set := p.Value()
	if set {
		return Some(part(value))
	}
	if p.IsReset() {
		return Optional[U]{}
	}
	return previous
}

// PatchSetOrReset is a Patch from a value that is always stated: nil states null, and so resets
// the field. A full report of a state, where nothing is left out, is built with it.
func PatchSetOrReset[T any](value *T) Patch[T] {
	if value == nil {
		return PatchReset[T]()
	}
	return PatchSet(*value)
}

// Ptr is the value as a pointer, for a reader of a row: nil when the field was left out or is null.
func (p Patch[T]) Ptr() *T {
	value, set := p.Value()
	if !set {
		return nil
	}
	return &value
}

// PatchOrKeep is a Patch that sets the field to the held value, and leaves the field as it was when
// the optional is absent.
func (o Optional[T]) PatchOrKeep() Patch[T] {
	if !o.Set {
		return PatchKeep[T]()
	}
	return PatchSet(o.Value)
}

// PatchOrReset is a Patch from a value that is always stated: an absent optional states null, and so
// resets the field.
func (o Optional[T]) PatchOrReset() Patch[T] {
	if !o.Set {
		return PatchReset[T]()
	}
	return PatchSet(o.Value)
}
