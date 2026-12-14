// Package js holds the facts JavaScript gives the TypeScript orch for free: number printing, the
// whitespace that trim and \s remove, the safe integer range, the quoting of JSON.stringify and the
// array index keys an object orders first. It imports no other internal package.
package js

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// MaxSafeInteger is Number.MAX_SAFE_INTEGER: the largest integer a JavaScript number holds exactly.
const MaxSafeInteger = 1<<53 - 1

// IsInteger is Number.isInteger(value): a finite whole number.
func IsInteger(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value == math.Trunc(value)
}

// IsSafeInteger is Number.isSafeInteger(value): a finite whole number whose absolute value is at most
// MaxSafeInteger.
func IsSafeInteger(value float64) bool {
	return IsInteger(value) && math.Abs(value) <= MaxSafeInteger
}

// IsSpace reports whether r is one of the characters String.prototype.trim removes and the regular
// expression \s matches: ECMAScript's WhiteSpace and LineTerminator. U+0085 is not among them.
func IsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ',
		'\u00a0', '\u1680',
		'\u2000', '\u2001', '\u2002', '\u2003', '\u2004', '\u2005', '\u2006', '\u2007', '\u2008', '\u2009', '\u200a',
		'\u2028', '\u2029', '\u202f', '\u205f', '\u3000', '\ufeff':
		return true
	}
	return false
}

// SpaceClass is the body of a regular-expression character class that matches what JavaScript's
// \s matches: write `[` + SpaceClass + `]` where a JavaScript pattern has \s, and
// `[^` + SpaceClass + `]` where it has \S.
var SpaceClass = spaceClass()

// spaceClass builds SpaceClass from IsSpace. Every character IsSpace accepts lies in the Basic
// Multilingual Plane, so the scan covers runes 0 to 0xFFFF, and each run of consecutive runes is
// written as one range.
func spaceClass() string {
	var class strings.Builder
	for start := rune(0); start <= 0xFFFF; {
		if !IsSpace(start) {
			start++
			continue
		}
		end := start
		for end < 0xFFFF && IsSpace(end+1) {
			end++
		}
		fmt.Fprintf(&class, `\x{%04x}`, start)
		if end > start {
			fmt.Fprintf(&class, `-\x{%04x}`, end)
		}
		start = end + 1
	}
	return class.String()
}

// Trim is String.prototype.trim: text without the leading and trailing characters IsSpace accepts.
func Trim(text string) string {
	return strings.TrimFunc(text, IsSpace)
}

// TrimStart is String.prototype.trimStart: text without its leading characters IsSpace accepts.
func TrimStart(text string) string {
	return strings.TrimLeftFunc(text, IsSpace)
}

// TrimEnd is String.prototype.trimEnd: text without its trailing characters IsSpace accepts.
func TrimEnd(text string) string {
	return strings.TrimRightFunc(text, IsSpace)
}

// Fields is text.trim().split(/\s+/) for a text that is not blank, and no fields for a blank one.
func Fields(text string) []string {
	return strings.FieldsFunc(text, IsSpace)
}

// Number is String(value) for a JavaScript number: "1000000", "1e+21", "0.1", "NaN", "Infinity". Zero
// prints without a sign, and an exponent appears only outside the range 1e-6 to 1e21.
func Number(value float64) string {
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

// Quote is JSON.stringify(text) for a string: the quoted text with the escapes for the quote, the
// backslash, the control characters \b, \f, \n, \r and \t, and every other control character as \u00XX.
// Nothing else is escaped.
func Quote(text string) string {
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

// ArrayIndex is the array index a property key names, as ECMAScript defines one: the canonical decimal
// form of an integer from 0 to 4294967294. ok is false for any other key, including one with a sign,
// a leading zero or a space.
func ArrayIndex(key string) (index uint32, ok bool) {
	number, err := strconv.ParseUint(key, 10, 32)
	if err != nil || number == math.MaxUint32 || strconv.FormatUint(number, 10) != key {
		return 0, false
	}
	return uint32(number), true
}

// Copy returns nil for a missing value and a pointer to a copy otherwise.
func Copy[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

// Convert returns nil for a missing value and a pointer to its converted value otherwise.
func Convert[T, U any](value *T, convert func(T) U) *U {
	if value == nil {
		return nil
	}
	converted := convert(*value)
	return &converted
}

// SameOptional is `a === b` for two optional values: true when both are absent, or both are present and
// hold equal values. Two present pointers compare by what they point at, never by address.
func SameOptional[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// Elements is the slice an optional slice holds, and nil for a missing one.
func Elements[T any](value *[]T) []T {
	if value == nil {
		return nil
	}
	return *value
}
