package orchd

import "fmt"

// ExpectVariant reads the variant V of a tagged union. Any other variant is an error: a caller that
// expects one variant names it once and fails on the rest.
func ExpectVariant[V any, Var any](union interface{ Variant() (Var, error) }) (V, error) {
	var want V
	variant, err := union.Variant()
	if err != nil {
		return want, err
	}
	switch typed := any(variant).(type) {
	case V:
		return typed, nil
	}
	return want, fmt.Errorf("the union holds %T, not %T", variant, want)
}
